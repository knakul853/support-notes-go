package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestListOwners(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	// A temporary table lives on one connection and hides any real notes table.
	cfg.MaxConns = 1
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "CREATE TEMPORARY TABLE notes (id serial primary key, owner text not null, body text not null)"); err != nil {
		t.Fatal(err)
	}

	get := func() string {
		rec := httptest.NewRecorder()
		(&server{db: pool}).handleListOwners(rec, httptest.NewRequest(http.MethodGet, "/owners", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("status %d: %s", rec.Code, rec.Body)
		}
		return strings.TrimSpace(rec.Body.String())
	}

	if got := get(); got != "[]" {
		t.Errorf("no notes: got %s", got)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO notes (owner, body) VALUES ('bob', 'a'), ('Zoe', 'b'), ('adam', 'c'), ('Zoe', 'd')"); err != nil {
		t.Fatal(err)
	}
	want := `[{"owner":"Zoe","notes":2},{"owner":"adam","notes":1},{"owner":"bob","notes":1}]`
	if got := get(); got != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
