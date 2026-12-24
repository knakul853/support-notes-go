package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDeleteNoteRejectsAnInvalidID(t *testing.T) {
	r := httptest.NewRequest("DELETE", "/notes/abc", nil)
	r.SetPathValue("id", "abc")
	w := httptest.NewRecorder()
	(&server{}).handleDeleteNote(w, r)
	if w.Code != http.StatusBadRequest {
		t.Errorf("got %d, want 400", w.Code)
	}
}
