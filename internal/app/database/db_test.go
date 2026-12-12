package database

import (
	"database/sql"
	"testing"

	"backend-go/internal/config"

	libsql "github.com/tursodatabase/libsql-client-go/libsql"
)

func TestInitDBRequiresTursoURL(t *testing.T) {
	for _, driver := range []string{"turso", "libsql"} {
		if _, err := InitDB(config.AppConfig{DBDriver: driver}); err == nil {
			t.Fatalf("expected an error when DB_DRIVER=%s without TURSO_DATABASE_URL", driver)
		}
	}
}

func TestInitDBRejectsUnsupportedDriver(t *testing.T) {
	if _, err := InitDB(config.AppConfig{DBDriver: "mysql"}); err == nil {
		t.Fatal("expected an error for an unsupported driver")
	}
}

func TestTursoConnectorAcceptsURLAndToken(t *testing.T) {
	connector, err := libsql.NewConnector("libsql://example.turso.io", libsql.WithAuthToken("test-token"))
	if err != nil {
		t.Fatalf("expected connector to be created: %v", err)
	}
	db := sql.OpenDB(connector)
	if err := db.Close(); err != nil {
		t.Fatalf("expected database to close: %v", err)
	}
}
