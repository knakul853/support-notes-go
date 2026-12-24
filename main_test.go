package main

import (
	"net/http/httptest"
	"testing"
)

func TestPreview(t *testing.T) {
	cases := []struct {
		body  string
		limit int
		want  string
	}{
		{"short", 0, "short"},
		{"short", 5, "short"},
		{"Welcome to support notes.", 7, "Welcome"},
		{"Café refund", 4, "Café"},
		{"日本語のメモ", 3, "日本語"},
		{"日本語のメモ", 6, "日本語のメモ"},
	}
	for _, c := range cases {
		if got := preview(c.body, c.limit); got != c.want {
			t.Errorf("preview(%q, %d) = %q, want %q", c.body, c.limit, got, c.want)
		}
	}
}

func TestPreviewLength(t *testing.T) {
	for _, raw := range []string{"0", "-1", "abc"} {
		if _, err := previewLength(httptest.NewRequest("GET", "/notes?preview="+raw, nil)); err == nil {
			t.Errorf("preview=%s was accepted", raw)
		}
	}
	if n, err := previewLength(httptest.NewRequest("GET", "/notes?preview=40", nil)); err != nil || n != 40 {
		t.Errorf("preview=40 gave %d, %v", n, err)
	}
}
