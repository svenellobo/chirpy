package auth

import (
	"fmt"
	"time"
	"net/http"
	"errors"
	"strings"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {

	now := time.Now()
	claims := jwt.RegisteredClaims{
		Issuer: "chirpy-access",
		IssuedAt: jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(expiresIn)),
		Subject: userID.String(),
	}
	

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)	

	ss, err := token.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}
	return ss, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	claims := jwt.RegisteredClaims{}

	token, err := jwt.ParseWithClaims(tokenString, &claims, func(t *jwt.Token) (any, error) {
		return []byte(tokenSecret), nil
	})
	if err != nil {		
		return uuid.Nil, fmt.Errorf("couldn't parse token: %w", err)
	}
	userID, err := token.Claims.GetSubject()
	if err != nil {		
		return uuid.Nil, fmt.Errorf("couldn't get token subject: %w", err) 
	}

	id, err := uuid.Parse(userID)
	if err != nil {		
		return uuid.Nil, fmt.Errorf("couldn't parse string into uuid: %w", err) 
	}

	return id,nil
}

func GetBearerToken(headers http.Header) (string, error) {
	auth := headers.Get("Authorization")
	if auth == "" {		
		return "", errors.New("authorization header is empty")
	}
	noPrefix, ok := strings.CutPrefix(auth, "Bearer ")
	if !ok  {
		return "", errors.New("authorization header is in wrong format")
	}	

	token := strings.TrimSpace(noPrefix)
	if token == "" {
		return "", errors.New("token is empty")
	}
	

	return token, nil

}