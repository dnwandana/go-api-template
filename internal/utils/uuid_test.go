package utils

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestNewUUID tests that a valid UUID v4 is generated
func TestNewUUID(t *testing.T) {
	uuid, err := NewUUID()
	assert.NoError(t, err)
	assert.NotEmpty(t, uuid)

	// regex for UUID v4
	uuidRegex := regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-4[a-f0-9]{3}-[89ab][a-f0-9]{3}-[a-f0-9]{12}$`)
	assert.True(t, uuidRegex.MatchString(uuid), "UUID format should be valid v4")
}
