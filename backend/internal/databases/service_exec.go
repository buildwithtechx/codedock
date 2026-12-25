package databases

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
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
		var cols []string
		if len(rows) > 0 {
			cols = extractFirstJSONObjectKeys(raw)
		} else {
			cols = fetchPostgresColumnOrder(ctx, ex, db, clean)
		}
		if cols == nil {
			cols = []string{}
		}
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

func extractFirstJSONObjectKeys(raw string) []string {
	dec := json.NewDecoder(strings.NewReader(raw))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('[') {
		return nil
	}
	if !dec.More() {
		return nil
	}
	tok, err = dec.Token()
	if err != nil || tok != json.Delim('{') {
		return nil
	}
	var keys []string
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			break
		}
		key, ok := keyTok.(string)
		if !ok {
			break
		}
		keys = append(keys, key)
		var discard json.RawMessage
		if err := dec.Decode(&discard); err != nil {
			break
		}
	}
	return keys
}

func fetchPostgresColumnOrder(ctx context.Context, ex containerExecutor, db *Database, cleanQuery string) []string {
	hdrQuery := fmt.Sprintf("SELECT * FROM (%s) _cd_hdr LIMIT 0;\n", cleanQuery)
	cmd := []string{"psql", "-X", "--csv", "-v", "ON_ERROR_STOP=1", "-U", db.Username, "-d", db.DatabaseName}
	stdout, _, exitCode, err := ex.Exec(ctx, db, cmd, hdrQuery)
	if err != nil || exitCode != 0 {
		return nil
	}
	raw := strings.TrimSpace(stdout)
	if raw == "" {
		return nil
	}
	rec, err := csv.NewReader(strings.NewReader(raw)).Read()
	if err != nil || len(rec) == 0 {
		return nil
	}
	return rec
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
	cmd := []string{bin, "-X", "-u", db.Username, "-p" + db.Password, db.DatabaseName}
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
	raw := strings.TrimSpace(stdout)
	if raw == "" {
		return &DatabaseQueryResponse{ExecutionTimeMs: time.Since(start).Milliseconds()}, nil
	}
	cols, rows, ok := parseMySQLXMLResult(raw)
	if !ok {
		return &DatabaseQueryResponse{
			Result:          raw,
			ExecutionTimeMs: time.Since(start).Milliseconds(),
		}, nil
	}
	return &DatabaseQueryResponse{
		Columns:         cols,
		Rows:            rows,
		RowCount:        len(rows),
		ExecutionTimeMs: time.Since(start).Milliseconds(),
	}, nil
}

type mysqlXMLField struct {
	Name  string `xml:"name,attr"`
	Nil   string `xml:"http://www.w3.org/2001/XMLSchema-instance nil,attr"`
	Value string `xml:",chardata"`
}

type mysqlXMLRow struct {
	Fields []mysqlXMLField `xml:"field"`
}

type mysqlXMLResultSet struct {
	XMLName xml.Name      `xml:"resultset"`
	Rows    []mysqlXMLRow `xml:"row"`
}

func parseMySQLXMLResult(raw string) ([]string, []map[string]any, bool) {
	dec := xml.NewDecoder(strings.NewReader(raw))
	var rs mysqlXMLResultSet
	if err := dec.Decode(&rs); err != nil && err != io.EOF {
		return nil, nil, false
	}
	if rs.XMLName.Local != "resultset" {
		return nil, nil, false
	}
	cols := []string{}
	colSeen := map[string]struct{}{}
	rows := make([]map[string]any, 0, len(rs.Rows))
	for _, r := range rs.Rows {
		row := make(map[string]any, len(r.Fields))
		for _, f := range r.Fields {
			if _, seen := colSeen[f.Name]; !seen {
				colSeen[f.Name] = struct{}{}
				cols = append(cols, f.Name)
			}
			if f.Nil == "true" {
				row[f.Name] = nil
			} else {
				row[f.Name] = f.Value
			}
		}
		rows = append(rows, row)
	}
	return cols, rows, true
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
