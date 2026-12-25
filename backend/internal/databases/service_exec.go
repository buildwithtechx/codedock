package databases

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"regexp"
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
	seen := map[string]struct{}{}
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			break
		}
		key, ok := keyTok.(string)
		if !ok {
			break
		}
		if _, exists := seen[key]; !exists {
			seen[key] = struct{}{}
			keys = append(keys, key)
		}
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
		if isRowReturningSQL(clean) {
			if metaCols := fetchMySQLColumnOrder(ctx, ex, db, bin, clean); len(metaCols) > 0 {
				return &DatabaseQueryResponse{
					Columns:         metaCols,
					Rows:            []map[string]any{},
					RowCount:        0,
					ExecutionTimeMs: time.Since(start).Milliseconds(),
				}, nil
			}
		}
		return &DatabaseQueryResponse{ExecutionTimeMs: time.Since(start).Milliseconds()}, nil
	}
	cols, rows, ok := parseMySQLXMLResult(raw)
	if !ok {
		return &DatabaseQueryResponse{
			Result:          raw,
			ExecutionTimeMs: time.Since(start).Milliseconds(),
		}, nil
	}
	if len(rows) == 0 && len(cols) == 0 && isRowReturningSQL(clean) {
		if metaCols := fetchMySQLColumnOrder(ctx, ex, db, bin, clean); len(metaCols) > 0 {
			cols = metaCols
		}
	}
	return &DatabaseQueryResponse{
		Columns:         cols,
		Rows:            rows,
		RowCount:        len(rows),
		ExecutionTimeMs: time.Since(start).Milliseconds(),
	}, nil
}

var (
	mysqlSimpleTableQueryRe = regexp.MustCompile("(?is)^\\s*(?:SELECT\\s+\\*\\s+FROM|TABLE)\\s+((?:`[^`]+`|[A-Za-z0-9_$]+)(?:\\.(?:`[^`]+`|[A-Za-z0-9_$]+))?)(?:\\s+(?:WHERE|ORDER\\s+BY|GROUP\\s+BY|HAVING|LIMIT)\\b.*)?$")
	mysqlSelectPrefixRe     = regexp.MustCompile("(?is)^SELECT\\s+(?:(?:ALL|DISTINCT|DISTINCTROW|HIGH_PRIORITY|STRAIGHT_JOIN|SQL_SMALL_RESULT|SQL_BIG_RESULT|SQL_BUFFER_RESULT|SQL_NO_CACHE|SQL_CALC_FOUND_ROWS)\\s+)*")
	mysqlAliasAsRe          = regexp.MustCompile("(?is)\\bAS\\s+(`(?:``|[^`])+`|\"(?:\"\"|[^\"])+\"|[A-Za-z0-9_$]+)\\s*$")
	mysqlSimpleColRefRe     = regexp.MustCompile("^(?:(?:`(?:``|[^`])+`|[A-Za-z0-9_$]+)\\.)?(`(?:``|[^`])+`|[A-Za-z0-9_$]+)$")
)

func unquoteMySQLIdent(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 2 && s[0] == '`' && s[len(s)-1] == '`' {
		return strings.ReplaceAll(s[1:len(s)-1], "``", "`")
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		return strings.ReplaceAll(s[1:len(s)-1], `""`, `"`)
	}
	return s
}

func quoteMySQLQualifiedTable(raw string) string {
	var parts []string
	var cur strings.Builder
	inQuote := false
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if ch == '`' {
			if inQuote && i+1 < len(raw) && raw[i+1] == '`' {
				cur.WriteString("``")
				i++
				continue
			}
			inQuote = !inQuote
			cur.WriteByte(ch)
			continue
		}
		if ch == '.' && !inQuote {
			parts = append(parts, quoteMySQLIdent(unquoteMySQLIdent(cur.String())))
			cur.Reset()
			continue
		}
		cur.WriteByte(ch)
	}
	if cur.Len() > 0 {
		parts = append(parts, quoteMySQLIdent(unquoteMySQLIdent(cur.String())))
	}
	return strings.Join(parts, ".")
}

func fetchMySQLColumnOrder(ctx context.Context, ex containerExecutor, db *Database, bin, cleanQuery string) []string {
	if m := mysqlSimpleTableQueryRe.FindStringSubmatch(cleanQuery); len(m) == 2 {
		tableRef := quoteMySQLQualifiedTable(m[1])
		if tableRef != "" {
			cmd := []string{bin, "-X", "-u", db.Username, "-p" + db.Password, db.DatabaseName}
			stdout, _, exitCode, err := ex.Exec(ctx, db, cmd, fmt.Sprintf("SHOW COLUMNS FROM %s;\n", tableRef))
			if err == nil && exitCode == 0 {
				if _, rows, ok := parseMySQLXMLResult(strings.TrimSpace(stdout)); ok && len(rows) > 0 {
					cols := make([]string, 0, len(rows))
					for _, r := range rows {
						if name, ok := r["Field"].(string); ok && name != "" {
							cols = append(cols, name)
						}
					}
					if len(cols) > 0 {
						return cols
					}
				}
			}
		}
	}
	return parseMySQLSelectColumns(cleanQuery)
}

func parseMySQLSelectColumns(cleanQuery string) []string {
	trimmed := strings.TrimSpace(cleanQuery)
	loc := mysqlSelectPrefixRe.FindStringIndex(trimmed)
	if loc == nil {
		return nil
	}
	rest := trimmed[loc[1]:]
	selectList := rest
	depth := 0
	var quote byte
	for i := 0; i < len(rest); i++ {
		ch := rest[i]
		if quote != 0 {
			if ch == '\\' && quote != '`' && i+1 < len(rest) {
				i++
				continue
			}
			if ch == quote {
				if i+1 < len(rest) && rest[i+1] == quote {
					i++
					continue
				}
				quote = 0
			}
			continue
		}
		if ch == '/' && i+1 < len(rest) && rest[i+1] == '*' {
			if end := strings.Index(rest[i+2:], "*/"); end >= 0 {
				i = i + 2 + end + 1
				continue
			}
			return nil
		}
		if (ch == '-' && i+1 < len(rest) && rest[i+1] == '-' && (i+2 >= len(rest) || rest[i+2] == ' ' || rest[i+2] == '\t' || rest[i+2] == '\n' || rest[i+2] == '\r')) || ch == '#' {
			if nl := strings.IndexByte(rest[i:], '\n'); nl >= 0 {
				i += nl
				continue
			}
			return nil
		}
		switch ch {
		case '\'', '"', '`':
			quote = ch
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 && (ch == 'F' || ch == 'f') && matchesWordAt(rest, i, "FROM") {
				selectList = rest[:i]
				i = len(rest)
			}
		}
	}
	if strings.TrimSpace(selectList) == "" {
		return nil
	}
	// Bail out on top-level set operations so column lists stay unambiguous.
	if hasTopLevelKeyword(rest, "UNION", "INTERSECT", "EXCEPT") {
		return nil
	}
	items := splitTopLevelCSV(selectList)
	cols := make([]string, 0, len(items))
	seen := map[string]struct{}{}
	for _, item := range items {
		expr := strings.TrimSpace(item)
		if expr == "" || expr == "*" || strings.HasSuffix(expr, ".*") {
			return nil
		}
		var label string
		if m := mysqlAliasAsRe.FindStringSubmatch(expr); len(m) == 2 {
			label = unquoteMySQLIdent(m[1])
		} else if m := mysqlSimpleColRefRe.FindStringSubmatch(expr); len(m) == 2 {
			label = unquoteMySQLIdent(m[1])
		} else {
			label = expr
		}
		if label != "" {
			if _, exists := seen[label]; !exists {
				seen[label] = struct{}{}
				cols = append(cols, label)
			}
		}
	}
	if len(cols) == 0 {
		return nil
	}
	return cols
}

func matchesWordAt(s string, idx int, word string) bool {
	end := idx + len(word)
	if end > len(s) {
		return false
	}
	if idx > 0 && isIdentChar(s[idx-1]) {
		return false
	}
	if end < len(s) && isIdentChar(s[end]) {
		return false
	}
	return strings.EqualFold(s[idx:end], word)
}

func isIdentChar(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9') || b == '_' || b == '$'
}

func hasTopLevelKeyword(s string, keywords ...string) bool {
	depth := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == '\\' && quote != '`' && i+1 < len(s) {
				i++
				continue
			}
			if ch == quote {
				if i+1 < len(s) && s[i+1] == quote {
					i++
					continue
				}
				quote = 0
			}
			continue
		}
		switch ch {
		case '\'', '"', '`':
			quote = ch
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		default:
			if depth == 0 {
				for _, kw := range keywords {
					if matchesWordAt(s, i, kw) {
						return true
					}
				}
			}
		}
	}
	return false
}

func splitTopLevelCSV(s string) []string {
	var parts []string
	start := 0
	depth := 0
	var quote byte
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if quote != 0 {
			if ch == '\\' && quote != '`' && i+1 < len(s) {
				i++
				continue
			}
			if ch == quote {
				if i+1 < len(s) && s[i+1] == quote {
					i++
					continue
				}
				quote = 0
			}
			continue
		}
		switch ch {
		case '\'', '"', '`':
			quote = ch
		case '(':
			depth++
		case ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				parts = append(parts, s[start:i])
				start = i + 1
			}
		}
	}
	parts = append(parts, s[start:])
	return parts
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
