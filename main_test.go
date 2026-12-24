package main

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestNotesLocked(t *testing.T) {
	if !notesLocked(&pgconn.PgError{Code: "55P03"}) {
		t.Error("a lock timeout was not recognized")
	}
	for _, err := range []error{nil, errors.New("boom"), &pgconn.PgError{Code: "42P01"}} {
		if notesLocked(err) {
			t.Errorf("%v was taken for a lock timeout", err)
		}
	}
}
