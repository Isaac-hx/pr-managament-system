package domain_test

import (
	"pr-management-system/internal/domain"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestValidateURL(t *testing.T) {
	validURLs := []string{
		"http://localhost:8080",
		"https://google.com",
		"https://github.com/golang/go?tab=readme-ov-file#installation",
	}

	for _, u := range validURLs {
		err := domain.ValidateURL(u)
		assert.NoError(t, err)
	}

	invalidURLs := []string{
		"",
		"ftp://files.example.com",
		"golang.org",
		"javascript:alert(1)",
	}

	for _, u := range invalidURLs {
		err := domain.ValidateURL(u)
		assert.ErrorIs(t, err, domain.ErrInvalidURL)
	}
}

func TestValidateAlias(t *testing.T) {
	validAliases := []string{"my-link", "doc_v1", "github2026"}
	for _, a := range validAliases {
		assert.NoError(t, domain.ValidateAlias(a))
	}

	invalidAliases := []string{"a", "ab", "invalid alias with space", "link@name", "a-very-long-alias-that-exceeds-the-maximum-length-allowed-in-the-system"}
	for _, a := range invalidAliases {
		assert.ErrorIs(t, domain.ValidateAlias(a), domain.ErrInvalidAlias)
	}
}

func TestURL_IsExpired(t *testing.T) {
	past := time.Now().UTC().Add(-1 * time.Hour)
	future := time.Now().UTC().Add(1 * time.Hour)

	expiredURL := &domain.URL{ExpiresAt: &past}
	assert.True(t, expiredURL.IsExpired())

	activeURL := &domain.URL{ExpiresAt: &future}
	assert.False(t, activeURL.IsExpired())

	noExpiryURL := &domain.URL{ExpiresAt: nil}
	assert.False(t, noExpiryURL.IsExpired())
}
