package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// App struct
type App struct {
	ctx context.Context
	db  *sql.DB
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

func (a *App) initDB(dbPath string) error {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o755); err != nil {
		return err
	}
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return err
	}
	if _, err := db.Exec(`CREATE TABLE IF NOT EXISTS nota (
		id INTEGER PRIMARY KEY CHECK (id = 1),
		texto TEXT NOT NULL,
		updated_at TEXT NOT NULL
	)`); err != nil {
		_ = db.Close()
		return err
	}
	a.db = db
	return nil
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	cfgDir, err := os.UserConfigDir()
	if err != nil {
		cfgDir = os.TempDir()
	}
	dbPath := filepath.Join(cfgDir, "minimarket-pos", "smoke.db")
	if err := a.initDB(dbPath); err != nil {
		fmt.Println("Error abriendo SQLite:", err)
	}
}

func (a *App) shutdown(ctx context.Context) {
	if a.db != nil {
		_ = a.db.Close()
	}
}

// LeerNota lee la fila guardada en SQLite.
func (a *App) LeerNota() (string, error) {
	if a.db == nil {
		return "", errors.New("base de datos no inicializada")
	}
	var texto, updatedAt string
	err := a.db.QueryRow(`SELECT texto, updated_at FROM nota WHERE id = 1`).Scan(&texto, &updatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s (guardado: %s)", texto, updatedAt), nil
}

// GuardarNota escribe o actualiza la fila en SQLite.
func (a *App) GuardarNota(texto string) (string, error) {
	if a.db == nil {
		return "", errors.New("base de datos no inicializada")
	}
	now := time.Now().Format(time.RFC3339)
	_, err := a.db.Exec(
		`INSERT INTO nota (id, texto, updated_at) VALUES (1, ?, ?)
		 ON CONFLICT(id) DO UPDATE SET texto = excluded.texto, updated_at = excluded.updated_at`,
		texto, now,
	)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s (guardado: %s)", texto, now), nil
}
