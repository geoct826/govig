package cache

import "testing"

func TestAccessSessionKey(t *testing.T) {
	got := AccessSessionKey("abc")
	if got != "access:session:abc" {
		t.Fatalf("key %q", got)
	}
}
