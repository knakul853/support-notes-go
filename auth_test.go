package main

import (
	"bytes"
	"testing"
)

func TestPasswordDigestMatchesOnlyOriginalPassword(t *testing.T) {
	salt, digest, err := passwordDigest("generated-password-123")
	if err != nil {
		t.Fatal(err)
	}
	if !passwordMatches("generated-password-123", salt, digest) {
		t.Fatal("expected the original password to match")
	}
	if passwordMatches("different-password", salt, digest) {
		t.Fatal("expected a different password to be rejected")
	}
}

func TestSessionTokenStoresOnlyDigest(t *testing.T) {
	token, digest, err := newSessionToken()
	if err != nil {
		t.Fatal(err)
	}
	if token == "" || len(digest) == 0 {
		t.Fatal("expected a token and digest")
	}
	if bytes.Contains(digest, []byte(token)) {
		t.Fatal("stored digest must not contain the bearer token")
	}
	if !bytes.Equal(digest, sessionTokenHash(token)) {
		t.Fatal("token digest is not reproducible")
	}
}
