package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newTestServer(t *testing.T) *server {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = "owners_test"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec("DROP SCHEMA IF EXISTS owners_test CASCADE")
	exec("CREATE SCHEMA owners_test")
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, "DROP SCHEMA owners_test CASCADE"); err != nil {
			t.Error(err)
		}
	})
	if err := initSchema(ctx, pool); err != nil {
		t.Fatal(err)
	}
	// Ignores punctuation when sorting, as the default en_US.utf8 does on Debian's Postgres.
	exec(`CREATE COLLATION ignore_punctuation (provider = icu, locale = 'en-u-ka-shifted')`)
	exec(`ALTER TABLE notes ALTER COLUMN owner TYPE text COLLATE ignore_punctuation`)
	exec("TRUNCATE notes")
	return &server{db: pool}
}

func TestListOwners(t *testing.T) {
	s := newTestServer(t)
	for _, owner := range []string{
		"albert", "al.smith", "alan", "al.jones", "alan", "Alma",
		"50% off", "500", "a_b", "axb", `c\d`, "cd",
		"mZ", "ma", "mB", "élan",
		"p12", "p11", "p10", "p09", "p08", "p07", "p06", "p05", "p04", "p03", "p02", "p01",
	} {
		if _, err := s.db.Exec(context.Background(), "INSERT INTO notes (owner, body) VALUES ($1, 'x')", owner); err != nil {
			t.Fatal(err)
		}
	}

	tests := []struct {
		name, query string
		status      int
		want        []string
	}{
		{"issue example", "?prefix=al", 200, []string{"al.jones", "al.smith", "alan", "albert"}},
		{"case is exact", "?prefix=Al", 200, []string{"Alma"}},
		{"mixed case sorts by letter", "?prefix=m", 200, []string{"ma", "mB", "mZ"}},
		{"only the first ten", "?prefix=p", 200, []string{"p01", "p02", "p03", "p04", "p05", "p06", "p07", "p08", "p09", "p10"}},
		{"percent is literal", "?prefix=50%25", 200, []string{"50% off"}},
		{"underscore is literal", "?prefix=a_", 200, []string{"a_b"}},
		{"backslash is literal", "?prefix=c%5C", 200, []string{`c\d`}},
		{"non-ascii", "?prefix=%C3%A9", 200, []string{"élan"}},
		{"middle of a name", "?prefix=lan", 200, []string{}},
		{"no match", "?prefix=zzz", 200, []string{}},
		{"nul byte", "?prefix=%00", 200, []string{}},
		{"invalid utf-8", "?prefix=%ff", 200, []string{}},
		{"empty prefix", "?prefix=", 400, nil},
		{"missing prefix", "", 400, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			s.handleListOwners(rec, httptest.NewRequest(http.MethodGet, "/owners"+tt.query, nil))
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.status, rec.Body)
			}
			if tt.status != http.StatusOK {
				return
			}
			var got []string
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatal(err)
			}
			if got == nil || !slices.Equal(got, tt.want) {
				t.Fatalf("owners = %s, want %q", rec.Body, tt.want)
			}
		})
	}
}
