package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestFirstNotes(t *testing.T) {
	notes := []Note{{ID: 1}, {ID: 2}, {ID: 3}}
	for query, want := range map[string]int{
		"":                           3,
		"limit=0":                    0,
		"limit=1":                    1,
		"limit=2":                    2,
		"limit=3":                    3,
		"limit=10":                   3,
		"limit=99999999999999999999": 3,
	} {
		values, err := url.ParseQuery(query)
		if err != nil {
			t.Fatal(err)
		}
		limit, err := parseLimit(values)
		if err != nil {
			t.Errorf("query %q: %v", query, err)
			continue
		}
		if got := len(firstNotes(notes, limit)); got != want {
			t.Errorf("query %q: got %d notes, want %d", query, got, want)
		}
	}
}

func TestListNotesRejectsInvalidLimit(t *testing.T) {
	for _, limit := range []string{"", "abc", "-1", "1.5"} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest(http.MethodGet, "/notes?limit="+limit, nil)
		(&server{}).handleListNotes(w, r)
		if w.Code != http.StatusBadRequest {
			t.Errorf("limit %q: got status %d, want 400", limit, w.Code)
		}
	}
}
