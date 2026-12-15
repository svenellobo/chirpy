package auth

import (
	"testing"
	
)



func TestHashAndCheck(t *testing.T) {
    hash, err := HashPassword("secret")
    if err != nil {
        t.Fatalf("hash failed: %v", err)
    }

    ok, err := CheckPasswordHash("secret", hash)
    if err != nil || !ok {
        t.Errorf("expected correct password to match")
    }

    ok, _ = CheckPasswordHash("wrong", hash)
    if ok {
        t.Errorf("expected wrong password not to match")
    }
}