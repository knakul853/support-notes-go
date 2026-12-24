package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestListQuery(t *testing.T) {
	query, args := listQuery(url.Values{})
	if strings.Contains(query, "WHERE") || len(args) != 0 {
		t.Errorf("no owner: got %q %v", query, args)
	}
	for _, owner := range []string{"alice", "al", "%", "_", ""} {
		query, args := listQuery(url.Values{"owner": {owner}})
		if !strings.Contains(query, "owner = $1") || len(args) != 1 || args[0] != owner {
			t.Errorf("owner %q: got %q %v", owner, query, args)
		}
	}
}

func TestListNotesAnswersWithoutTheDatabase(t *testing.T) {
	cases := []struct {
		query  string
		status int
		body   string
	}{
		{"owner=%00", http.StatusOK, "[]"},
		{"owner=alice%00", http.StatusOK, "[]"},
		{"owner=%ff", http.StatusOK, "[]"},
		{"owner=%zz", http.StatusBadRequest, `{"error":"invalid query string"}`},
		{"owner=a;b", http.StatusBadRequest, `{"error":"invalid query string"}`},
	}
	for _, c := range cases {
		t.Run(c.query, func(t *testing.T) {
			rec := httptest.NewRecorder()
			(&server{}).handleListNotes(rec, httptest.NewRequest(http.MethodGet, "/notes?"+c.query, nil))
			if got := strings.TrimSpace(rec.Body.String()); rec.Code != c.status || got != c.body {
				t.Errorf("got %d %s, want %d %s", rec.Code, got, c.status, c.body)
			}
		})
	}
}
