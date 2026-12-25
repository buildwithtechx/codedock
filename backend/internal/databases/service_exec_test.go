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
}

func (f *fakeContainerExec) Exec(_ context.Context, _ *Database, cmd []string, stdin string) (string, string, int, error) {
	f.lastCmd = cmd
	f.lastIn = stdin
	return f.stdout, f.stderr, f.exitCode, f.err
}

func TestExecPostgresQuerySelectAndDDL(t *testing.T) {
	db := &Database{Engine: DatabaseEnginePostgres, Username: "codedock", DatabaseName: "app"}

	ex := &fakeContainerExec{stdout: `[{"id":1,"label":"first"},{"id":2,"label":"second"}]`}
	res, err := execPostgresQuery(context.Background(), ex, db, "SELECT id, label FROM items;")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(ex.lastIn, "json_agg") {
		t.Fatalf("expected json_agg wrapper, got %q", ex.lastIn)
	}
	if res.RowCount != 2 || len(res.Columns) != 2 {
		t.Fatalf("unexpected result: %+v", res)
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
	mysqlDB := &Database{Engine: DatabaseEngineMySQL, Password: "pw", DatabaseName: "app"}
	ex := &fakeContainerExec{stdout: "id\tname\n1\talice\n2\tNULL\n"}
	res, err := execMySQLQuery(context.Background(), ex, mysqlDB, "SELECT * FROM users")
	if err != nil {
		t.Fatalf("unexpected mysql error: %v", err)
	}
	if res.RowCount != 2 || res.Rows[1]["name"] != nil {
		t.Fatalf("unexpected mysql rows: %+v", res)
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
