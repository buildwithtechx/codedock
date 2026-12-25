package projects

import (
	"database/sql"
	"testing"

	"codedock/backend/internal/testdb"
)

func openPGTestDB(t *testing.T) *sql.DB {
	t.Helper()
	return testdb.Open(t)
}
