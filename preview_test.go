package main

import "testing"

func TestPreview(t *testing.T) {
	for _, tc := range []struct {
		body   string
		length int
		want   string
	}{
		{"Invoice is late", 7, "Invoice"},
		{"short", 50, "short"},
	} {
		if got := preview(tc.body, tc.length); got != tc.want {
			t.Errorf("preview(%q, %d) = %q, want %q", tc.body, tc.length, got, tc.want)
		}
	}
}
