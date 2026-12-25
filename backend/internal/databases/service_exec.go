package databases

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

type containerExecutor interface {
	Exec(ctx context.Context, db *Database, cmd []string, stdin string) (stdout, stderr string, exitCode int, err error)
}

func (s *Service) containerExec() (containerExecutor, bool) {
	ex, ok := s.deployer.(containerExecutor)
	return ex, ok
}

func quotePGIdent(ident string) string {
	return `"` + strings.ReplaceAll(ident, `"`, `""`) + `"`
}

func quoteMySQLIdent(ident string) string {
	return "`" + strings.ReplaceAll(ident, "`", "``") + "`"
}

func isRowReturningSQL(query string) bool {
	trimmed := strings.TrimSpace(query)
	if trimmed == "" {
		return false
	}
	upper := strings.ToUpper(trimmed)
	for _, prefix := range []string{"SELECT", "WITH", "SHOW", "EXPLAIN", "VALUES", "TABLE"} {
		if strings.HasPrefix(upper, prefix+" ") || strings.HasPrefix(upper, prefix+"\n") || strings.HasPrefix(upper, prefix+"\t") || upper == prefix {
			return true
		}
	}
	return strings.Contains(upper, " RETURNING ")
}

func stripTrailingSemicolon(query string) string {
	return strings.TrimRight(strings.TrimSpace(query), "; \t\r\n")
}

func execPostgresQuery(ctx context.Context, ex containerExecutor, db *Database, query string) (*DatabaseQueryResponse, error) {
	start := time.Now()
	clean := stripTrailingSemicolon(query)
	if clean == "" {
		return &DatabaseQueryResponse{}, nil
	}

	if isRowReturningSQL(clean) {
		wrapped := fmt.Sprintf("SELECT COALESCE(json_agg(_cd_row), '[]'::json) FROM (%s) _cd_row;", clean)
		cmd := []string{"psql", "-X", "-A", "-t", "-v", "ON_ERROR_STOP=1", "-U", db.Username, "-d", db.DatabaseName}
		stdout, stderr, exitCode, err := ex.Exec(ctx, db, cmd, wrapped)
		if err != nil {
			return nil, err
		}
		if exitCode != 0 {
			msg := strings.TrimSpace(stderr)
			if msg == "" {
				msg = strings.TrimSpace(stdout)
			}
			return nil, fmt.Errorf("postgres query failed: %s", msg)
		}
		raw := strings.TrimSpace(stdout)
		if raw == "" {
			raw = "[]"
		}
		var rows []map[string]any
		if err := json.Unmarshal([]byte(raw), &rows); err != nil {
			return &DatabaseQueryResponse{
				Result:          raw,
				ExecutionTimeMs: time.Since(start).Milliseconds(),
			}, nil
		}
		colSet := map[string]struct{}{}
		for _, r := range rows {
			for k := range r {
				colSet[k] = struct{}{}
			}
		}
		cols := make([]string, 0, len(colSet))
		for k := range colSet {
			cols = append(cols, k)
		}
		sort.Strings(cols)
		if rows == nil {
			rows = []map[string]any{}
		}
		return &DatabaseQueryResponse{
			Columns:         cols,
			Rows:            rows,
			RowCount:        len(rows),
			ExecutionTimeMs: time.Since(start).Milliseconds(),
		}, nil
	}

	cmd := []string{"psql", "-X", "-v", "ON_ERROR_STOP=1", "-U", db.Username, "-d", db.DatabaseName}
	stdout, stderr, exitCode, err := ex.Exec(ctx, db, cmd, clean+";\n")
	if err != nil {
		return nil, err
	}
	if exitCode != 0 {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = strings.TrimSpace(stdout)
		}
		return nil, fmt.Errorf("postgres query failed: %s", msg)
	}
	return &DatabaseQueryResponse{
		Result:          strings.TrimSpace(stdout),
		ExecutionTimeMs: time.Since(start).Milliseconds(),
	}, nil
}

func execPostgresSchemas(ctx context.Context, ex containerExecutor, db *Database) ([]TableSchema, error) {
	query := `SELECT COALESCE(json_agg(t), '[]'::json) FROM (
		SELECT table_name, column_name, data_type, is_nullable
		FROM information_schema.columns
		WHERE table_schema = 'public'
		ORDER BY table_name, ordinal_position
	) t;`
	cmd := []string{"psql", "-X", "-A", "-t", "-v", "ON_ERROR_STOP=1", "-U", db.Username, "-d", db.DatabaseName}
	stdout, stderr, exitCode, err := ex.Exec(ctx, db, cmd, query)
	if err != nil {
		return nil, err
	}
	if exitCode != 0 {
		return nil, fmt.Errorf("postgres schema query failed: %s", strings.TrimSpace(stderr))
	}
	var rows []struct {
		TableName  string `json:"table_name"`
		ColumnName string `json:"column_name"`
		DataType   string `json:"data_type"`
		IsNullable string `json:"is_nullable"`
	}
	raw := strings.TrimSpace(stdout)
	if raw == "" {
		raw = "[]"
	}
	if err := json.Unmarshal([]byte(raw), &rows); err != nil {
		return nil, fmt.Errorf("parse schema response: %w", err)
	}
	tableOrder := []string{}
	schemaMap := map[string][]ColumnSchema{}
	for _, r := range rows {
		if _, exists := schemaMap[r.TableName]; !exists {
			tableOrder = append(tableOrder, r.TableName)
		}
		schemaMap[r.TableName] = append(schemaMap[r.TableName], ColumnSchema{
			Name:       r.ColumnName,
			Type:       r.DataType,
			IsNullable: r.IsNullable == "YES",
		})
	}
	schemas := make([]TableSchema, 0, len(tableOrder))
	for _, t := range tableOrder {
		schemas = append(schemas, TableSchema{Name: t, Columns: schemaMap[t]})
	}
	return schemas, nil
}

func execMySQLQuery(ctx context.Context, ex containerExecutor, db *Database, query string) (*DatabaseQueryResponse, error) {
	start := time.Now()
	clean := stripTrailingSemicolon(query)
	if clean == "" {
		return &DatabaseQueryResponse{}, nil
	}
	bin := "mysql"
	if strings.EqualFold(string(db.Engine), "mariadb") {
		bin = "mariadb"
	}
	cmd := []string{bin, "-B", "-u", "root", "-p" + db.Password, db.DatabaseName}
	stdout, stderr, exitCode, err := ex.Exec(ctx, db, cmd, clean+";\n")
	if err != nil {
		return nil, err
	}
	if exitCode != 0 {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = strings.TrimSpace(stdout)
		}
		return nil, fmt.Errorf("mysql query failed: %s", msg)
	}
	lines := strings.Split(strings.TrimRight(stdout, "\r\n"), "\n")
	if len(lines) == 0 || lines[0] == "" {
		return &DatabaseQueryResponse{ExecutionTimeMs: time.Since(start).Milliseconds()}, nil
	}
	cols := strings.Split(lines[0], "\t")
	rows := make([]map[string]any, 0, len(lines)-1)
	for _, line := range lines[1:] {
		parts := strings.Split(line, "\t")
		row := make(map[string]any, len(cols))
		for i, c := range cols {
			if i < len(parts) {
				if parts[i] == "NULL" {
					row[c] = nil
				} else {
					row[c] = parts[i]
				}
			}
		}
		rows = append(rows, row)
	}
	return &DatabaseQueryResponse{
		Columns:         cols,
		Rows:            rows,
		RowCount:        len(rows),
		ExecutionTimeMs: time.Since(start).Milliseconds(),
	}, nil
}

func execRedisCommand(ctx context.Context, ex containerExecutor, db *Database, command string) (*DatabaseQueryResponse, error) {
	start := time.Now()
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return &DatabaseQueryResponse{}, nil
	}
	cmd := []string{"redis-cli", "--no-auth-warning"}
	if db.Password != "" {
		cmd = append(cmd, "-a", db.Password)
	}
	cmd = append(cmd, parts...)
	stdout, stderr, exitCode, err := ex.Exec(ctx, db, cmd, "")
	if err != nil {
		return nil, err
	}
	if exitCode != 0 {
		msg := strings.TrimSpace(stderr)
		if msg == "" {
			msg = strings.TrimSpace(stdout)
		}
		return nil, fmt.Errorf("redis command failed: %s", msg)
	}
	return &DatabaseQueryResponse{
		Result:          strings.TrimSpace(stdout),
		ExecutionTimeMs: time.Since(start).Milliseconds(),
	}, nil
}
