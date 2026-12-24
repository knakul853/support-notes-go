package main

import (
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
