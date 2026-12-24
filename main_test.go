package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNoteHandlersRejectAnInvalidID(t *testing.T) {
	s := &server{}
	handlers := map[string]http.HandlerFunc{
		"GET":    s.handleGetNote,
		"DELETE": s.handleDeleteNote,
	}
	for method, handler := range handlers {
		for _, id := range []string{"abc", "1.5", "2147483648", "-2147483649", "99999999999999999999"} {
			t.Run(method+" "+id, func(t *testing.T) {
				r := httptest.NewRequest(method, "/notes/"+id, nil)
				r.SetPathValue("id", id)
				w := httptest.NewRecorder()
				handler(w, r)
				if w.Code != http.StatusBadRequest {
					t.Errorf("got %d, want 400", w.Code)
				}
			})
		}
	}
}
