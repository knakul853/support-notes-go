package main

import (
	"strings"
	"testing"
)

func TestNoteTopic(t *testing.T) {
	cases := []struct {
		name, sent, want string
		ok               bool
	}{
		{"left out", "", "general", true},
		{"kept as sent", "billing", "billing", true},
		{"longest", strings.Repeat("a", 20), strings.Repeat("a", 20), true},
		{"spaces kept", " a ", " a ", true},
		{"longest in runes", strings.Repeat("é", 20), strings.Repeat("é", 20), true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, ok := noteTopic(c.sent)
			if got != c.want || ok != c.ok {
				t.Fatalf("noteTopic(%q) = %q, %v; want %q, %v", c.sent, got, ok, c.want, c.ok)
			}
		})
	}
	if _, ok := noteTopic(strings.Repeat("a", 21)); ok {
		t.Fatal("a 21 character topic was accepted")
	}
	if _, ok := noteTopic("a\x00b"); ok {
		t.Fatal("a topic with a null character was accepted")
	}
}
