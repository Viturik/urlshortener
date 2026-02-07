package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPOST_Shorten(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		wantStatus     int
		wantJSONFields bool
	}{
		{
			name:           "ok",
			body:           `{"url":"http://example.com/long/path"}`,
			wantStatus:     http.StatusOK,
			wantJSONFields: true,
		},
		{
			name:       "bad json",
			body:       `{"url":`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid url",
			body:       `{"url":"not-a-url"}`,
			wantStatus: http.StatusBadRequest,
		},
	}

	shortener := NewURLShortener()
	handler := routes(shortener)

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/shorten", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			res := rec.Result()
			defer res.Body.Close()

			if res.StatusCode != tt.wantStatus {
				t.Fatalf("status=%d want=%d body=%s", res.StatusCode, tt.wantStatus, rec.Body.String())
			}

			if tt.wantJSONFields {
				var resp shortenResponse
				if err := json.NewDecoder(res.Body).Decode(&resp); err != nil {
					t.Fatalf("decode json: %v", err)
				}
				if resp.OriginalURL == "" || resp.ShortURL == "" {
					t.Fatalf("expected fields set, got: %+v", resp)
				}
				if len(resp.ShortURL) < 6 || len(resp.ShortURL) > 8 {
					t.Fatalf("short id length invalid: %q", resp.ShortURL)
				}
			}
		})
	}
}

func TestGET_Redirect(t *testing.T) {
	tests := []struct {
		name       string
		setupID    string
		setupURL   string
		targetPath string
		wantStatus int
		wantLoc    string
	}{
		{
			name:       "редирект найден",
			setupID:    "abc123",
			setupURL:   "http://example.com",
			targetPath: "/abc123",
			wantStatus: http.StatusFound,
			wantLoc:    "http://example.com",
		},
		{
			name:       "404 если нет",
			targetPath: "/missing",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			shortener := NewURLShortener()
			if tt.setupID != "" {
				shortener.mu.Lock()
				shortener.urls[tt.setupID] = tt.setupURL
				shortener.mu.Unlock()
			}

			handler := routes(shortener)

			req := httptest.NewRequest(http.MethodGet, tt.targetPath, nil)
			rec := httptest.NewRecorder()

			handler.ServeHTTP(rec, req)

			res := rec.Result()
			defer res.Body.Close()

			if res.StatusCode != tt.wantStatus {
				t.Fatalf("status=%d want=%d", res.StatusCode, tt.wantStatus)
			}

			if tt.wantLoc != "" {
				loc := res.Header.Get("Location")
				if loc != tt.wantLoc {
					t.Fatalf("Location=%q want=%q", loc, tt.wantLoc)
				}
			}
		})
	}
}
