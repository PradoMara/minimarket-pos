package main

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestGuardarYLeerNotaPersisteTrasReabrir(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "smoke.db")

	app1 := NewApp()
	if err := app1.initDB(dbPath); err != nil {
		t.Fatalf("initDB 1: %v", err)
	}
	vacio, err := app1.LeerNota()
	if err != nil {
		t.Fatalf("LeerNota inicial: %v", err)
	}
	if vacio != "" {
		t.Fatalf("esperaba vacío inicial, obtuvo %q", vacio)
	}
	if _, err := app1.GuardarNota("hola minimarket"); err != nil {
		t.Fatalf("GuardarNota: %v", err)
	}
	app1.shutdown(t.Context())

	// Simula reinicio abriendo nuevamente el mismo archivo SQLite.
	app2 := NewApp()
	if err := app2.initDB(dbPath); err != nil {
		t.Fatalf("initDB 2: %v", err)
	}
	defer app2.shutdown(t.Context())

	leido, err := app2.LeerNota()
	if err != nil {
		t.Fatalf("LeerNota tras reinicio: %v", err)
	}
	if !strings.HasPrefix(leido, "hola minimarket (guardado: ") {
		t.Fatalf("esperaba registro persistido, obtuvo %q", leido)
	}
}
