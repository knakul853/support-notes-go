package main

import (
	"strings"
	"testing"
)

func TestBodyTooLongCountsCharacters(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{
		{"2000 ASCII", strings.Repeat("x", 2000), false},
		{"2001 ASCII", strings.Repeat("x", 2001), true},
		{"2000 two-byte", strings.Repeat("\u00e9", 2000), false},
		{"2000 emoji", strings.Repeat("\U0001F600", 2000), false},
		{"2001 two-byte", strings.Repeat("\u00e9", 2001), true},
	}
	for _, c := range cases {
		if got := bodyTooLong(c.body); got != c.want {
			t.Errorf("%s: bodyTooLong = %v, want %v", c.name, got, c.want)
		}
	}
}
