package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestHashAndVerifyPassword tests the password hashing and verification process
func TestHashAndVerifyPassword(t *testing.T) {
	password := "my-secret-password"

	// test hash
	hash, err := HashPassword(password)
	assert.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.Contains(t, hash, "$argon2id$")

	// test verify correct
	match, err := VerifyPassword(password, hash)
	assert.NoError(t, err)
	assert.True(t, match)

	// test verify incorrect
	match, err = VerifyPassword("wrong-password", hash)
	assert.NoError(t, err)
	assert.False(t, match)
}

// TestVerifyPasswordInvalidHash tests the behavior when an invalid hash format is provided
func TestVerifyPasswordInvalidHash(t *testing.T) {
	match, err := VerifyPassword("password", "invalid-hash-format")
	assert.NoError(t, err) // should not panic, but return false or error depending on implementation
	assert.False(t, match)
}
