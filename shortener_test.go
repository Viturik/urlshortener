package main

import "testing"

func TestURLShortener_Shorten(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{{"валидный HTTP URL", "http://example.com", false},
		{"валидный HTTPS URL", "https://google.com/search?q=test", false},
		{"невалидный URL", "not-a-url", true},
		{"пустая строка", "", true},
		{"нет схемы", "example.com/path", true},
		{"неверная схема", "ftp://example.com", true},
		{"без хоста", "http:///path", true},
	}

	shortener := NewURLShortener()
	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := shortener.Shorten(tt.url)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ошибка = %v, ожидали wantErr = %v", err, tt.wantErr)
			}
			if !tt.wantErr {
				if len(shortID) < 6 || len(shortID) > 8 {
					t.Errorf("ожидали длину 6-8, получили %d (%q)", len(shortID), shortID)
				}
			}
		})
	}
}

func TestURLShortener_GetOriginal(t *testing.T) {
	tests := []struct {
		name     string
		setupID  string
		setupURL string
		queryID  string
		wantURL  string
		wantErr  bool
	}{
		{
			name:     "существующий short id",
			setupID:  "abc123",
			setupURL: "http://example.com",
			queryID:  "abc123",
			wantURL:  "http://example.com",
			wantErr:  false,
		},
		{
			name:    "несуществующий short id",
			queryID: "missing",
			wantErr: true,
		},
		{
			name:    "пустой short id",
			queryID: "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			s := NewURLShortener()
			if tt.setupID != "" {
				s.mu.Lock()
				s.urls[tt.setupID] = tt.setupURL
				s.mu.Unlock()
			}

			got, err := s.GetOriginal(tt.queryID)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, tt.wantErr)
			}
			if !tt.wantErr && got != tt.wantURL {
				t.Errorf("got=%q want=%q", got, tt.wantURL)
			}
		})
	}
}

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want bool
	}{
		{"ok http", "http://example.com", true},
		{"ok https", "https://example.com/a/b?q=1", true},
		{"spaces", "  https://example.com  ", true},
		{"empty", "", false},
		{"garbage", "not-a-url", false},
		{"no scheme", "example.com", false},
		{"ftp", "ftp://example.com", false},
		{"no host", "http:///path", false},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidURL(tt.in); got != tt.want {
				t.Errorf("isValidURL(%q)=%v want=%v", tt.in, got, tt.want)
			}
		})
	}
}
