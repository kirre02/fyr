package storage

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/kirre02/fyr/internal/checker"
	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var migrations embed.FS

type SQLite struct {
	db *sql.DB
}

func NewSQLite() (*SQLite, error) {
	configDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("get user config directory: %w", err)
	}

	appDir := filepath.Join(configDir, "fyr")

	if err := os.MkdirAll(appDir, 0755); err != nil {
		return nil, fmt.Errorf("create application directory: %w", err)
	}

	return Open(filepath.Join(appDir, "fyr.db"))
}

func Open(dbPath string) (*SQLite, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	if err := migrate(db); err != nil {
		db.Close()
		return nil, fmt.Errorf("run migrations: %w", err)
	}

	return &SQLite{db: db}, nil
}

func migrate(db *sql.DB) error {
	goose.SetBaseFS(migrations)

	if err := goose.SetDialect("sqlite3"); err != nil {
		return fmt.Errorf("set migration dialect: %w", err)
	}

	if err := goose.Up(db, "migrations"); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}

	return nil
}

func (s *SQLite) Close() error {
	return s.db.Close()
}

func (s *SQLite) Save(ctx context.Context, r checker.Result) error {

	var errText string
	if r.Err != nil {
		errText = r.Err.Error()
	}

	_, err := s.db.ExecContext(ctx, `
	INSERT INTO checks (url, status, status_code, response_ms, checked_at, error)
	VALUES (?, ?, ?, ?, ?, ?) `,
		r.URL, r.Status,
		r.StatusCode, r.ResponseTime.Milliseconds(),
		r.CheckedAt.Unix(), errText,
	)
	if err != nil {
		return fmt.Errorf("save check result: %w", err)
	}

	return nil
}

func (s *SQLite) Uptime(ctx context.Context, url string, since time.Time) (float64, bool, error) {
	var pct sql.NullFloat64

	err := s.db.QueryRowContext(ctx, `
		SELECT 100.0 * SUM(status = 'up') / COUNT(*)
		FROM checks WHERE url = ? AND checked_at >= ?`,
		url, since.Unix(),
	).Scan(&pct)
	if err != nil {
		return 0, false, fmt.Errorf("query uptime: %w", err)
	}

	return pct.Float64, pct.Valid, nil
}
