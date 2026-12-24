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
		{"caf\u00e9 bill", 4, "caf\u00e9"},
		{"\U0001F600 thanks", 1, "\U0001F600"},
		{"cafe\u0301 bill", 4, "cafe\u0301"},
		{"\U0001F468\u200d\U0001F469\u200d\U0001F467 called", 1, "\U0001F468\u200d\U0001F469\u200d\U0001F467"},
	} {
		if got := preview(tc.body, tc.length); got != tc.want {
			t.Errorf("preview(%q, %d) = %q, want %q", tc.body, tc.length, got, tc.want)
		}
	}
}
