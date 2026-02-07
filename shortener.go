package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"sync"
)

var (
	ErrInvalidURL = errors.New("invalid url")
	ErrNotFound   = errors.New("short url nor found")
)

type URLShortener struct {
	urls map[string]string
	mu   sync.RWMutex
}

func NewURLShortener() *URLShortener {
	return &URLShortener{
		urls: make(map[string]string),
	}
}

// Shorten создает короткий идентификатор для URL
func (us *URLShortener) Shorten(originalURL string) (string, error) {
	if !isValidURL(originalURL) {
		return "", ErrInvalidURL
	}
	const maxAttempts = 20
	for i := 0; i < maxAttempts; i++ {
		shortID := generateShortID()

		us.mu.Lock()
		_, exists := us.urls[shortID]
		if !exists {
			us.urls[shortID] = originalURL
			us.mu.Unlock()
			return shortID, nil
		}
		us.mu.Unlock()
	}
	return "", fmt.Errorf("failed to generate unique short id")
}

// GetOriginal возвращает оригинальный URL по короткому ID
func (us *URLShortener) GetOriginal(shortID string) (string, error) {
	if shortID == "" {
		return "", ErrNotFound
	}

	us.mu.RLock()
	original, ok := us.urls[shortID]
	us.mu.RUnlock()

	if !ok {
		return "", ErrNotFound
	}
	return original, nil
}

// generateShortID генерирует случайный короткий идентификатор
func generateShortID() string {
	// TODO: генерация случайной строки 6-8 символов
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	s := base64.RawURLEncoding.EncodeToString(b)
	if len(s) < 7 {
		return s
	}
	return s[:7]
}

// isValidURL проверяет корректность URL
func isValidURL(str string) bool {
	str = strings.TrimSpace(str)
	if str == "" {
		return false
	}
	u, err := url.Parse(str)
	if err != nil {
		return false
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return false
	}
	if u.Host == "" {
		return false
	}
	return true
}
