package auth

import (
	"errors"
	"testing"
	"time"
    "net/http"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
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

func TestJWTCreationAndValidation(t *testing.T) {
    userID := uuid.New()

    token, err := MakeJWT(userID, "secret", time.Minute)
    if err != nil {
        t.Fatalf("token creation failed: %v", err)

    }

    gotID, err := ValidateJWT(token, "secret")
    if err != nil {
        t.Fatalf("validation failed: %v", err)
    }

    if userID != gotID {
        t.Errorf("uuids don't match: got %v, want %v", gotID, userID)
    } 

}

func TestExpiredToken(t *testing.T) {
    userID := uuid.New()

    token, err := MakeJWT(userID, "secret", -time.Minute)
    if err != nil {
        t.Fatalf("token creation failed: %v", err)

    }

    _ , err = ValidateJWT(token, "secret")
    if !errors.Is(err, jwt.ErrTokenExpired) {
        t.Fatalf("expected token expired error, got: %v", err)
    }

}

func TestWrongSecret(t *testing.T) {
    userID := uuid.New()

    token, err := MakeJWT(userID, "secret", time.Minute)
    if err != nil {
        t.Fatalf("token creation failed: %v", err)

    }

    _, err = ValidateJWT(token, "wrong")
    if !errors.Is(err, jwt.ErrTokenSignatureInvalid) {
        t.Fatalf("expected invalid signature error, got: %v", err)
    }

}

func TestWrongBearerToken(t *testing.T) {
    tests := []struct {
        name string
        input string
        want string
        wantErr bool
    }{
        {name: "positive", input: "Bearer abc123", want: "abc123", wantErr: false},
        {name: "empty", input: "", want: "", wantErr: true},
        {name: "no prefix", input: "abc123", want: "", wantErr: true},
        {name: "no token", input: "Bearer ", want: "", wantErr: true},
        
    }

    for _ , tc := range tests {
        t.Run(tc.name, func(t *testing.T) {
            headers := http.Header{}
            headers.Set("Authorization", tc.input)
            got, err := GetBearerToken(headers)
            if (err != nil) != tc.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tc.wantErr)
			}
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
