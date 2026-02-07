package main

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
)

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

func routes(shortener *URLShortener) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/shorten", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handleShorten(shortener, w, r)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/shorten" {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		handleRedirect(shortener, w, r)
	})

	return mux
}

func handleShorten(shortener *URLShortener, w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	shortID, err := shortener.Shorten(req.URL)
	if err != nil {
		if errors.Is(err, ErrInvalidURL) {
			http.Error(w, "invalid url", http.StatusBadRequest)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	resp := shortenResponse{
		ShortURL:    shortID,
		OriginalURL: req.URL,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}

func handleRedirect(shortener *URLShortener, w http.ResponseWriter, r *http.Request) {
	shortID := strings.TrimPrefix(r.URL.Path, "/")
	if shortID == "" {
		http.NotFound(w, r)
		return
	}

	original, err := shortener.GetOriginal(shortID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, original, http.StatusFound) // 302
}
