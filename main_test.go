package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUpdateNoteRejectsABadRequest(t *testing.T) {
	cases := []struct{ name, id, body string }{
		{"id is not a number", "abc", `{"body":"new"}`},
		{"id is larger than a note id can be", "2147483648", `{"body":"new"}`},
		{"body is not json", "1", `new`},
		{"text after the json", "1", `{"body":"new"} extra`},
		{"body has a NUL character", "1", `{"body":"a\u0000b"}`},
		{"body is empty", "1", `{"body":""}`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest("PUT", "/notes/"+c.id, strings.NewReader(c.body))
			r.SetPathValue("id", c.id)
			w := httptest.NewRecorder()
			(&server{}).handleUpdateNote(w, r)
			if w.Code != http.StatusBadRequest {
				t.Errorf("got %d, want 400", w.Code)
			}
		})
	}
}
