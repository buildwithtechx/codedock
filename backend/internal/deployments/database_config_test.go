package deployments

import (
	"slices"
	"testing"

	"codedock/backend/internal/databases"
)

func TestDatabaseBuildContainerConfigResolvesOneClickPlaceholders(t *testing.T) {
	d := &DatabaseDeployer{}

	for _, tc := range []struct {
		engine databases.DatabaseEngine
		want   []string
	}{
		{
			engine: databases.DatabaseEnginePostgres,
			want:   []string{"POSTGRES_USER=myuser", "POSTGRES_PASSWORD=supersecret", "POSTGRES_DB=my_app_db"},
		},
		{
			engine: databases.DatabaseEngineMariaDB,
			want:   []string{"MARIADB_ROOT_PASSWORD=supersecret", "MARIADB_USER=myuser", "MARIADB_PASSWORD=supersecret", "MARIADB_DATABASE=my_app_db"},
		},
	} {
		_, env, _, _, err := d.buildContainerConfig(&databases.Database{
			Engine:       tc.engine,
			Username:     "myuser",
			Password:     "supersecret",
			DatabaseName: "my_app_db",
		})
		if err != nil {
			t.Fatalf("%s buildContainerConfig: %v", tc.engine, err)
		}
		for _, want := range tc.want {
			if !slices.Contains(env, want) {
				t.Errorf("%s expected env %q in %v", tc.engine, want, env)
			}
		}
	}
}
