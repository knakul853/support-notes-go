package main

import "testing"

func TestFirstNotes(t *testing.T) {
	notes := []Note{{ID: 1}, {ID: 2}, {ID: 3}}
	for limit, want := range map[string]int{"": 3, "1": 1, "2": 2, "3": 3, "10": 3} {
		if got := len(firstNotes(notes, limit)); got != want {
			t.Errorf("limit %q: got %d notes, want %d", limit, got, want)
		}
	}
}
