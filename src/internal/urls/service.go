// Package urls implements URL validation, short code allocation, ownership,
// listing, deletion, and public redirect lookups.
package urls

import (
	"context"
	"errors"
	"net"
	"net/url"
	"strconv"
	"strings"
	"time"

	"url-shortener/internal/libs"
)

const (
	defaultBaseURL      = "http://localhost:8080"
	defaultMaxURLLength = 2048
	maxShortCodeRetries = 5
	defaultListLimit    = 20
	maxListLimit        = 100
)

// RateLimiter applies the per-user URL creation limit.
type RateLimiter interface {
	AllowCreateURL(ctx context.Context, userID int64) (bool, error)
}

// Service contains the URL shortening business rules.
type Service struct {
	repo         Repository
	rateLimiter  RateLimiter
	baseURL      string
	maxURLLength int
}

// NewService creates a URL service with default base URL and length limits.
func NewService(repo Repository, rateLimiter RateLimiter) *Service {
	return NewServiceWithConfig(repo, rateLimiter, defaultBaseURL, defaultMaxURLLength)
}

// NewServiceWithConfig creates a URL service with explicit public base URL and
// maximum accepted URL length.
func NewServiceWithConfig(repo Repository, rateLimiter RateLimiter, baseURL string, maxURLLength int) *Service {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	if maxURLLength <= 0 {
		maxURLLength = defaultMaxURLLength
	}
	return &Service{
		repo:         repo,
		rateLimiter:  rateLimiter,
		baseURL:      baseURL,
		maxURLLength: maxURLLength,
	}
}

// CreateURL applies the creation limit, normalizes the URL, reuses an existing
// global mapping when possible, and allocates a new short code otherwise.
func (s *Service) CreateURL(ctx context.Context, userID int64, rawURL string) (URL, error) {
	if s.rateLimiter != nil {
		allowed, err := s.rateLimiter.AllowCreateURL(ctx, userID)
		if err != nil {
			return URL{}, err
		}
		if !allowed {
			return URL{}, ErrRateLimited
		}
	}

	normalized, err := NormalizeURL(rawURL, s.maxURLLength)
	if err != nil {
		return URL{}, err
	}

	existing, err := s.repo.URLByOriginalURL(ctx, normalized)
	switch {
	case err == nil:
		if err := s.repo.CreateUserURL(ctx, userID, existing.ID); err != nil {
			return URL{}, err
		}
		return existing, nil
	case errors.Is(err, ErrNotFound):
	default:
		return URL{}, err
	}

	for attempt := 0; attempt < maxShortCodeRetries; attempt++ {
		code, err := libs.GenerateShortCodeN(libs.ShortCodeLength)
		if err != nil {
			return URL{}, err
		}

		created, err := s.repo.CreateURL(ctx, normalized, code)
		if err == nil {
			if err := s.repo.CreateUserURL(ctx, userID, created.ID); err != nil {
				return URL{}, err
			}
			return created, nil
		}
		if errors.Is(err, ErrOriginalURLConflict) {
			existing, err := s.repo.URLByOriginalURL(ctx, normalized)
			if err != nil {
				return URL{}, err
			}
			if err := s.repo.CreateUserURL(ctx, userID, existing.ID); err != nil {
				return URL{}, err
			}
			return existing, nil
		}
		if errors.Is(err, ErrShortCodeConflict) {
			continue
		}
		return URL{}, err
	}

	return URL{}, ErrShortCodeExhausted
}

// ListURLs returns one page of the user's active URL associations.
func (s *Service) ListURLs(ctx context.Context, userID int64, limit int, cursor string) ([]URL, string, error) {
	if limit <= 0 {
		limit = defaultListLimit
	}
	if limit > maxListLimit {
		limit = maxListLimit
	}
	return s.repo.ListUserURLs(ctx, userID, limit, cursor)
}

// DeleteURL soft-deletes the user's association with a global URL.
func (s *Service) DeleteURL(ctx context.Context, userID, urlID int64) error {
	if userID <= 0 || urlID <= 0 {
		return ErrNotFound
	}
	return s.repo.SoftDeleteUserURL(ctx, userID, urlID)
}

// ResolveURL returns the original URL for a public short code.
func (s *Service) ResolveURL(ctx context.Context, shortCode string) (string, error) {
	if !ValidShortCode(shortCode) {
		return "", ErrNotFound
	}
	found, err := s.repo.URLByShortCode(ctx, shortCode)
	if err != nil {
		return "", err
	}
	return found.OriginalURL, nil
}

// ToResponse converts a domain URL into the API response shape.
func (s *Service) ToResponse(item URL) Response {
	return Response{
		ID:        strconv.FormatInt(item.ID, 10),
		ShortCode: item.ShortCode,
		ShortURL:  s.ShortURL(item.ShortCode),
		URL:       item.OriginalURL,
		CreatedAt: item.CreatedAt.UTC().Format(time.RFC3339),
	}
}

// ShortURL builds the complete public short URL.
func (s *Service) ShortURL(shortCode string) string {
	return s.baseURL + "/" + shortCode
}

// NormalizeURL validates a submitted URL and applies conservative
// normalization to the scheme and host so deduplication is deterministic.
func NormalizeURL(raw string, maxLength int) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrInvalidURL
	}
	if maxLength <= 0 {
		maxLength = defaultMaxURLLength
	}
	if len(raw) > maxLength {
		return "", ErrInvalidURL
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return "", ErrInvalidURL
	}
	if parsed.Opaque != "" || parsed.Host == "" {
		return "", ErrInvalidURL
	}

	scheme := strings.ToLower(parsed.Scheme)
	if scheme != "http" && scheme != "https" {
		return "", ErrInvalidURL
	}

	hostname := strings.ToLower(parsed.Hostname())
	if hostname == "" {
		return "", ErrInvalidURL
	}

	port := parsed.Port()
	if (scheme == "http" && port == "80") || (scheme == "https" && port == "443") {
		port = ""
	}

	parsed.Scheme = scheme
	switch {
	case port != "":
		parsed.Host = net.JoinHostPort(hostname, port)
	case strings.Contains(hostname, ":"):
		parsed.Host = "[" + hostname + "]"
	default:
		parsed.Host = hostname
	}

	normalized := parsed.String()
	if len(normalized) > maxLength {
		return "", ErrInvalidURL
	}
	return normalized, nil
}

// ValidShortCode reports whether value only contains Base62 characters.
func ValidShortCode(shortCode string) bool {
	if shortCode == "" || len(shortCode) > 64 {
		return false
	}
	for _, char := range shortCode {
		if !strings.ContainsRune(libs.Alphabet, char) {
			return false
		}
	}
	return true
}
