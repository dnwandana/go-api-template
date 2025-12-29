package utils

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestGenerateAndVerifyToken tests the token generation and verification process
func TestGenerateAndVerifyToken(t *testing.T) {
	secret := "test-secret"
	userID := "user-123"
	duration := "1m"

	// test generation
	token, err := GenerateToken(userID, secret, duration)
	assert.NoError(t, err)
	assert.NotEmpty(t, token)

	// test verification
	claims, err := VerifyToken(token, secret)
	assert.NoError(t, err)
	assert.Equal(t, userID, claims.UserID)
	// Check expiry using RegisteredClaims.ExpiresAt
	assert.True(t, claims.ExpiresAt.Time.Unix() > time.Now().Unix())

	// test invalid secret
	_, err = VerifyToken(token, "wrong-secret")
	assert.ErrorIs(t, err, ErrInvalidToken)

	// test malformed token
	_, err = VerifyToken("invalid.token.string", secret)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

// TestExpiredToken tests the behavior when a token has expired
func TestExpiredToken(t *testing.T) {
	secret := "test-secret"
	userID := "user-123"
	// generate token with negative duration (expired)
	duration := "-1m"

	token, err := GenerateToken(userID, secret, duration)
	assert.NoError(t, err)

	_, err = VerifyToken(token, secret)
	assert.ErrorIs(t, err, ErrExpiredToken)
}
