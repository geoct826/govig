package cache

import "testing"

func TestUserScopesKey(t *testing.T) {
	if got := UserScopesKey("u1"); got != "scope:user:u1" {
		t.Fatalf("key %q", got)
	}
}
