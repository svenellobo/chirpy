package main

import (
	"encoding/json"
	"net/http"
	"strings"
)

func handlerValidateChirp(w http.ResponseWriter, r *http.Request) {
	type parameter struct {
		Body string `json:"body"`
	}

	decoder := json.NewDecoder(r.Body)
	params := parameter{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, 400, "Something went wrong", err)
		return
	}

	if len(params.Body) > 140 {
		respondWithError(w, 400, "Chirp is too long", err)
		return
	}

	type cleanedBody struct {
		Clean string `json:"cleaned_body"`
	}

	clean := cleanedBody{
		Clean: replaceForbiddenWord(params.Body),
	}

	respondWithJSON(w, 200, clean)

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
