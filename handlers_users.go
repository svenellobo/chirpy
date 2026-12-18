package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/svenellobo/chirpy/internal/auth"
	"github.com/svenellobo/chirpy/internal/database"
)

type User struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Email     string    `json:"email"`
	Token     string    `json:"token"`
	RefreshToken string `json:"refresh_token"`
}

func (cfg *apiConfig) handlerCreateUser(w http.ResponseWriter, r *http.Request) {
	type parameters struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	decoder := json.NewDecoder(r.Body)
	params := parameters{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 500, "Couldn't decode parameters", err)
		return
	}

	if params.Email == "" {
		respondWithError(w, 400, "Email is required", nil)
		return
	}

	if params.Password == "" {
		respondWithError(w, 400, "Password is required", nil)
		return
	}

	/* if len(params.Password) < 8 {
		respondWithError(w, 400, "Password is too short", nil)
		return
	}

	if len(params.Password) > 128 {
		respondWithError(w, 400, "Password is too long", nil)
		return
	} */

	hashedPass, err := auth.HashPassword(params.Password)
	if err != nil {
		respondWithError(w, 400, "Password hashing problem", err)
		return
	}

	databaseUser := database.CreateUserParams{
		Email:          params.Email,
		HashedPassword: hashedPass,
	}

	newUser, err := cfg.db.CreateUser(r.Context(), databaseUser)
	if err != nil {
		respondWithError(w, 500, "Unable to create the user", err)
		return
	}

	returningUser := databaseUserToUser(newUser)

	respondWithJSON(w, 201, returningUser)

}

func (cfg *apiConfig) handlerLogin(w http.ResponseWriter, r *http.Request) {
	type parameter struct {
		Password string `json:"password"`
		Email    string `json:"email"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameter{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "Couldn't decode parameters", err)
		return
	}

	if params.Email == "" {
		respondWithError(w, 400, "Email field is empty", nil)
		return
	}

	if params.Password == "" {
		respondWithError(w, 400, "Password field is empty", nil)
		return
	}

	user, err := cfg.db.GetUser(r.Context(), params.Email)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, 401, "Incorrect email or password", nil)
		return
	}
	if err != nil {
		respondWithError(w, 401, "Incorrect email or password", err)
		return
	}

	match, err := auth.CheckPasswordHash(params.Password, user.HashedPassword)
	if err != nil {
		respondWithError(w, 401, "Incorrect email or password", err)
		return
	}

	if !match {
		respondWithError(w, 401, "Incorrect email or password", nil)
		return
	}

	returningUser := databaseUserToUser(user)

	refreshToken := auth.MakeRefreshToken()	


	accToken, err := auth.MakeJWT(returningUser.ID, cfg.secret, time.Hour)
	if err != nil {
		respondWithError(w, 500, "Problem with token creation", err)
		return
	}

	dbRefreshToken := database.CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    returningUser.ID,
		ExpiresAt: time.Now().Add(24 * 60 * time.Hour),
	}

	savedRefreshToken, err := cfg.db.CreateRefreshToken(r.Context(), dbRefreshToken)
	if err != nil {
		respondWithError(w, 500, "Refresh token saving to database failure", err)
		return
	}

	returningUser.Token = accToken
	returningUser.RefreshToken = savedRefreshToken.Token


	respondWithJSON(w, 200, returningUser)

}

func databaseUserToUser(u database.User) User {
	return User{
		ID:        u.ID,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
		Email:     u.Email,
	}
}
