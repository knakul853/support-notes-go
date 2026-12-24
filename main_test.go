package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newTestServer(t *testing.T) *server {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	pool, err := pgxpool.New(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := initSchema(t.Context(), pool); err != nil {
		t.Fatal(err)
	}
	return &server{db: pool}
}

func insertNote(t *testing.T, s *server, body string) int {
	t.Helper()
	var id int
	err := s.db.QueryRow(t.Context(), "INSERT INTO notes (owner, body) VALUES ('carol', $1) RETURNING id", body).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := s.db.Exec(context.Background(), "DELETE FROM notes WHERE id = $1", id); err != nil {
			t.Errorf("delete note: %v", err)
		}
	})
	return id
}

func appendNote(s *server, id, payload string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodPost, "/notes/"+id+"/append", strings.NewReader(payload))
	req.SetPathValue("id", id)
	rec := httptest.NewRecorder()
	s.handleAppendNote(rec, req)
	return rec
}

func TestAppendNote(t *testing.T) {
	s := newTestServer(t)
	id := strconv.Itoa(insertNote(t, s, "first"))

	tests := []struct {
		name, id, payload string
		status            int
		body              string
	}{
		{"adds a line", id, `{"text":"second"}`, http.StatusOK, "first\nsecond"},
		{"keeps the text as sent", id, `{"text":" it's 100%\nü "}`, http.StatusOK, "first\nsecond\n it's 100%\nü "},
		{"empty text", id, `{"text":""}`, http.StatusBadRequest, ""},
		{"no text", id, `{}`, http.StatusBadRequest, ""},
		{"bad json", id, `{`, http.StatusBadRequest, ""},
		{"bad id", "abc", `{"text":"x"}`, http.StatusBadRequest, ""},
		{"missing note", "2147483647", `{"text":"x"}`, http.StatusNotFound, ""},
		{"missing note above the id range", "9999999999", `{"text":"x"}`, http.StatusNotFound, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := appendNote(s, tt.id, tt.payload)
			if rec.Code != tt.status {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tt.status, rec.Body)
			}
			if tt.status != http.StatusOK {
				return
			}
			var n Note
			if err := json.Unmarshal(rec.Body.Bytes(), &n); err != nil {
				t.Fatal(err)
			}
			if strconv.Itoa(n.ID) != id || n.Owner != "carol" || n.Body != tt.body {
				t.Fatalf("note = %+v, want body %q", n, tt.body)
			}
		})
	}
}

func TestAppendNoteWaitsForAnotherChange(t *testing.T) {
	s := newTestServer(t)
	id := insertNote(t, s, "first")

	tx, err := s.db.Begin(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(context.Background())
	if _, err := tx.Exec(t.Context(), "UPDATE notes SET body = body || E'\\ntheirs' WHERE id = $1", id); err != nil {
		t.Fatal(err)
	}

	done := make(chan *httptest.ResponseRecorder, 1)
	go func() { done <- appendNote(s, strconv.Itoa(id), `{"text":"mine"}`) }()

	select {
	case rec := <-done:
		t.Fatalf("append did not wait: %d %s", rec.Code, rec.Body)
	case <-time.After(3 * time.Second):
	}
	if err := tx.Commit(t.Context()); err != nil {
		t.Fatal(err)
	}

	rec := <-done
	want := fmt.Sprintf(`{"id":%d,"owner":"carol","body":"first\ntheirs\nmine"}`, id)
	if rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != want {
		t.Fatalf("append = %d %s, want 200 %s", rec.Code, rec.Body, want)
	}
}
