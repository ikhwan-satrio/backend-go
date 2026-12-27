package database

import (
	"backend-go/internal/config"
	"database/sql"
	"fmt"
	"strings"

	libsql "github.com/tursodatabase/libsql-client-go/libsql"
	"gorm.io/driver/postgres"
	sqlite "gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func InitDB(cfg config.AppConfig) (*gorm.DB, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.DBDriver)) {
	case "", "postgres":
		return gorm.Open(postgres.Open(cfg.DBUrl), &gorm.Config{Logger: newDBLogger()})
	case "turso", "libsql":
		return openTurso(cfg)
	default:
		return nil, fmt.Errorf("unsupported DB_DRIVER %q (supported: postgres, turso)", cfg.DBDriver)
	}
}

func openTurso(cfg config.AppConfig) (*gorm.DB, error) {
	tursoURL := strings.TrimSpace(cfg.TursoURL)
	if tursoURL == "" {
		return nil, fmt.Errorf("TURSO_DATABASE_URL is required when DB_DRIVER=turso")
	}
	if strings.HasPrefix(strings.ToLower(tursoURL), "turso://") {
		tursoURL = "libsql://" + tursoURL[len("turso://"):]
	}

	var opts []libsql.Option
	if token := strings.TrimSpace(cfg.TursoToken); token != "" {
		opts = append(opts, libsql.WithAuthToken(token))
	}

	connector, err := libsql.NewConnector(tursoURL, opts...)
	if err != nil {
		return nil, fmt.Errorf("create turso connector: %w", err)
	}

	sqlDB := sql.OpenDB(connector)
	db, err := gorm.Open(sqlite.New(sqlite.Config{Conn: sqlDB}), &gorm.Config{Logger: newDBLogger()})
	if err != nil {
		sqlDB.Close()
		return nil, fmt.Errorf("connect to turso: %w", err)
	}

	return db, nil
}
