package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/svenellobo/chirpy/internal/auth"
	"github.com/svenellobo/chirpy/internal/database"
)

type Chirp struct {
	ID        uuid.UUID `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Body      string    `json:"body"`
	UserID    uuid.UUID `json:"user_id"`
}

func (cfg *apiConfig) handlerCreateChirp(w http.ResponseWriter, r *http.Request) {
	type parameter struct {
		Body   string    `json:"body"`
		
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, 401, "Unauthorized", err)
		return
	}

	userID, err := auth.ValidateJWT(token, cfg.secret)
	if err != nil {
		respondWithError(w, 401, "Unauthorized", err)
		return
	}

	decoder := json.NewDecoder(r.Body)
	params := parameter{}
	err = decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "Couldn't decode parameters", err)
		return
	}
	

	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long", nil)
		return
	}
	if len(params.Body) == 0 {
		respondWithError(w, 400, "Empty chirps are not allowed", nil)
		return
	}

	clean := replaceForbiddenWord(params.Body)

	chirpStruct := database.CreateChirpParams{
		Body:   clean,
		UserID: userID,
	}

	chirp, err := cfg.db.CreateChirp(r.Context(), chirpStruct)
	if err != nil {
		respondWithError(w, 500, "Couldn't create the chirp", err)
		return
	}

	returningChirp := databaseChirpToChirp(chirp)

	respondWithJSON(w, 201, returningChirp)

}

func replaceForbiddenWord(body string) string {
	words := strings.Split(body, " ")

	for i, word := range words {
		if _, ok := forbiddenWords[strings.ToLower(word)]; ok {
			words[i] = "****"
		}
	}

	return strings.Join(words, " ")

}

func (cfg *apiConfig) handlerGetAllChirps(w http.ResponseWriter, r *http.Request) {
	chirps, err := cfg.db.GetAllChirps(r.Context())
	if err != nil {
		respondWithError(w, 500, "Failed to retrieve chirps from database", err)
		return
	}

	allChirps := make([]Chirp, len(chirps))
	for i, chirp := range chirps {
		allChirps[i] = databaseChirpToChirp(chirp)
	}

	respondWithJSON(w, 200, allChirps)
}

func (cfg *apiConfig) handlerGetChirp(w http.ResponseWriter, r *http.Request) {
	chirpID := r.PathValue("chirpID")

	id, err := uuid.Parse(chirpID)
	if err != nil {
		respondWithError(w, 400, "Not a valid chirp ID", err)
		return
	}

	chirp, err := cfg.db.GetChirp(r.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, 404, "Chirp was not found", nil)
		return
	}
	if err != nil {
		respondWithError(w, 500, "Failed to retrieve chirp from database", err)
		return
	}

	returningChirp := databaseChirpToChirp(chirp)

	respondWithJSON(w, 200, returningChirp)

}

func databaseChirpToChirp(ch database.Chirp) Chirp {
	return Chirp{
		ID:        ch.ID,
		CreatedAt: ch.CreatedAt,
		UpdatedAt: ch.UpdatedAt,
		Body:      ch.Body,
		UserID:    ch.UserID,
	}
}
