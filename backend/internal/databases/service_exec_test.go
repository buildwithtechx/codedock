package databases

import (
	"context"
	"strings"
	"testing"
)

type fakeContainerExec struct {
	stdout   string
	stderr   string
	exitCode int
	err      error
	lastCmd  []string
	lastIn   string
	calls    []fakeExecCall
	handler  func(cmd []string, stdin string) (string, string, int, error)
}

type fakeExecCall struct {
	cmd   []string
	stdin string
}

func (f *fakeContainerExec) Exec(_ context.Context, _ *Database, cmd []string, stdin string) (string, string, int, error) {
	f.lastCmd = cmd
	f.lastIn = stdin
	f.calls = append(f.calls, fakeExecCall{cmd: cmd, stdin: stdin})
	if f.handler != nil {
		return f.handler(cmd, stdin)
	}
	return f.stdout, f.stderr, f.exitCode, f.err
}

func TestExecPostgresQuerySelectAndDDL(t *testing.T) {
	db := &Database{Engine: DatabaseEnginePostgres, Username: "codedock", DatabaseName: "app"}

	ex := &fakeContainerExec{stdout: `[{"z_col":1,"a_col":"first","m_col":null},{"z_col":2,"a_col":"second","m_col":"ok"}]`}
	res, err := execPostgresQuery(context.Background(), ex, db, "SELECT z_col, a_col, m_col FROM items;")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(ex.lastIn, "json_agg") {
		t.Fatalf("expected json_agg wrapper, got %q", ex.lastIn)
	}
	wantCols := []string{"z_col", "a_col", "m_col"}
	if res.RowCount != 2 || len(res.Columns) != 3 || strings.Join(res.Columns, ",") != strings.Join(wantCols, ",") {
		t.Fatalf("expected columns %v in order, got %+v", wantCols, res.Columns)
	}

	emptyEx := &fakeContainerExec{
		handler: func(cmd []string, stdin string) (string, string, int, error) {
			if strings.Contains(stdin, "LIMIT 0") {
				return "z_col,a_col,m_col\n", "", 0, nil
			}
			return "[]\n", "", 0, nil
		},
	}
	emptyRes, err := execPostgresQuery(context.Background(), emptyEx, db, "SELECT z_col, a_col, m_col FROM items WHERE false;")
	if err != nil {
		t.Fatalf("unexpected empty query error: %v", err)
	}
	if emptyRes.RowCount != 0 || strings.Join(emptyRes.Columns, ",") != strings.Join(wantCols, ",") {
		t.Fatalf("expected empty query to preserve columns %v, got %+v", wantCols, emptyRes.Columns)
	}

	ddl := &fakeContainerExec{stdout: "CREATE TABLE\n"}
	res, err = execPostgresQuery(context.Background(), ddl, db, "CREATE TABLE items (id int)")
	if err != nil {
		t.Fatalf("unexpected DDL error: %v", err)
	}
	if res.Result != "CREATE TABLE" {
		t.Fatalf("expected CREATE TABLE result, got %q", res.Result)
	}
}

func TestExecPostgresSchemas(t *testing.T) {
	db := &Database{Engine: DatabaseEnginePostgres, Username: "codedock", DatabaseName: "app"}
	ex := &fakeContainerExec{stdout: `[{"table_name":"items","column_name":"id","data_type":"integer","is_nullable":"NO"},{"table_name":"items","column_name":"label","data_type":"text","is_nullable":"YES"}]`}
	schemas, err := execPostgresSchemas(context.Background(), ex, db)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(schemas) != 1 || schemas[0].Name != "items" || len(schemas[0].Columns) != 2 {
		t.Fatalf("unexpected schemas: %+v", schemas)
	}
}

func TestExecMySQLAndRedis(t *testing.T) {
	mysqlDB := &Database{Engine: DatabaseEngineMySQL, Username: "appuser", Password: "pw", DatabaseName: "app"}
	xmlOut := `<?xml version="1.0"?>
<resultset statement="SELECT * FROM users" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
  <row>
    <field name="z_id">1</field>
    <field name="name">NULL</field>
    <field name="note" xsi:nil="true" />
  </row>
  <row>
    <field name="z_id">2</field>
    <field name="name">alice</field>
    <field name="note"></field>
  </row>
</resultset>`
	ex := &fakeContainerExec{stdout: xmlOut}
	res, err := execMySQLQuery(context.Background(), ex, mysqlDB, "SELECT z_id, name, note FROM users")
	if err != nil {
		t.Fatalf("unexpected mysql error: %v", err)
	}
	// Verify DB username is used instead of root.
	cmdStr := strings.Join(ex.lastCmd, " ")
	if !strings.Contains(cmdStr, "-u appuser") || strings.Contains(cmdStr, "-u root") {
		t.Fatalf("expected mysql command to run as appuser, got %v", ex.lastCmd)
	}
	// Verify column order and literal "NULL" vs SQL NULL vs empty string.
	if strings.Join(res.Columns, ",") != "z_id,name,note" {
		t.Fatalf("unexpected column order: %v", res.Columns)
	}
	if res.RowCount != 2 {
		t.Fatalf("expected 2 rows, got %d", res.RowCount)
	}
	if res.Rows[0]["name"] != "NULL" {
		t.Fatalf("expected literal string \"NULL\", got %#v", res.Rows[0]["name"])
	}
	if res.Rows[0]["note"] != nil {
		t.Fatalf("expected SQL NULL to be nil, got %#v", res.Rows[0]["note"])
	}
	if res.Rows[1]["note"] != "" {
		t.Fatalf("expected empty string, got %#v", res.Rows[1]["note"])
	}

	redisDB := &Database{Engine: DatabaseEngineRedis, Password: "pw"}
	rex := &fakeContainerExec{stdout: "PONG\n"}
	rres, err := execRedisCommand(context.Background(), rex, redisDB, "PING")
	if err != nil {
		t.Fatalf("unexpected redis error: %v", err)
	}
	if rres.Result != "PONG" {
		t.Fatalf("expected PONG, got %q", rres.Result)
	}
}

func TestQuoteIdentifiers(t *testing.T) {
	if got := quotePGIdent(`bad"name`); got != `"bad""name"` {
		t.Fatalf("quotePGIdent() = %q", got)
	}
	if got := quoteMySQLIdent("bad`name"); got != "`bad``name`" {
		t.Fatalf("quoteMySQLIdent() = %q", got)
	}
}

func TestExtractFirstJSONObjectKeysDeduplicates(t *testing.T) {
	raw := `[{"id":1,"name":"alice","id":2,"name":"bob","email":"a@example.com"}]`
	got := extractFirstJSONObjectKeys(raw)
	want := []string{"id", "name", "email"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("extractFirstJSONObjectKeys() = %v, want %v", got, want)
	}
}

func TestExecMySQLEmptyResultPreservesColumns(t *testing.T) {
	mysqlDB := &Database{Engine: DatabaseEngineMySQL, Username: "appuser", Password: "pw", DatabaseName: "app"}
	emptyXML := `<?xml version="1.0"?>
<resultset statement="SELECT * FROM users WHERE false" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
</resultset>`
	showColsXML := `<?xml version="1.0"?>
<resultset statement="SHOW COLUMNS FROM users">
  <row><field name="Field">id</field><field name="Type">int</field></row>
  <row><field name="Field">email</field><field name="Type">varchar(255)</field></row>
  <row><field name="Field">created_at</field><field name="Type">datetime</field></row>
</resultset>`

	// Empty <resultset> for SELECT * queries SHOW COLUMNS.
	ex := &fakeContainerExec{
		handler: func(_ []string, stdin string) (string, string, int, error) {
			if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(stdin)), "SHOW COLUMNS FROM") {
				if !strings.Contains(stdin, "`users`") {
					t.Fatalf("expected quoted table name in SHOW COLUMNS, got %q", stdin)
				}
				return showColsXML, "", 0, nil
			}
			return emptyXML, "", 0, nil
		},
	}
	res, err := execMySQLQuery(context.Background(), ex, mysqlDB, "SELECT * FROM users WHERE false")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.RowCount != 0 || strings.Join(res.Columns, ",") != "id,email,created_at" {
		t.Fatalf("expected empty rows with columns [id email created_at], got rowCount=%d cols=%v", res.RowCount, res.Columns)
	}

	// Completely empty stdout (observed in some MySQL/MariaDB CLI builds) also falls back cleanly.
	emptyStdoutEx := &fakeContainerExec{
		handler: func(_ []string, stdin string) (string, string, int, error) {
			if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(stdin)), "SHOW COLUMNS FROM") {
				return showColsXML, "", 0, nil
			}
			return "", "", 0, nil
		},
	}
	res, err = execMySQLQuery(context.Background(), emptyStdoutEx, mysqlDB, "SELECT * FROM users WHERE 1=0")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res.RowCount != 0 || strings.Join(res.Columns, ",") != "id,email,created_at" {
		t.Fatalf("expected empty stdout to preserve columns [id email created_at], got rowCount=%d cols=%v", res.RowCount, res.Columns)
	}

	// Explicit column list preserves aliases and deduplicates repeated labels without running SHOW COLUMNS.
	explicitEx := &fakeContainerExec{stdout: emptyXML}
	res, err = execMySQLQuery(context.Background(), explicitEx, mysqlDB, "SELECT u.id, o.id, u.email AS user_email, COUNT(o.id) AS total FROM users u JOIN orders o ON o.user_id = u.id WHERE false")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(explicitEx.calls) != 1 {
		t.Fatalf("expected single exec call for explicit select list, got %d", len(explicitEx.calls))
	}
	if res.RowCount != 0 || strings.Join(res.Columns, ",") != "id,user_email,total" {
		t.Fatalf("expected columns [id user_email total], got rowCount=%d cols=%v", res.RowCount, res.Columns)
	}
}
