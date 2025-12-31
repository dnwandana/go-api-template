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

// TestValidate tests that a valid UUID is validated
func TestValidate(t *testing.T) {
	tests := []struct {
		name  string
		id    string
		valid bool
	}{
		{
			name:  "valid uuid v1",
			id:    "8b775288-e644-11f0-b60d-325096b39f47",
			valid: true,
		},
		{
			name:  "valid uuid v2",
			id:    "000003e8-e644-21f0-b600-325096b39f47",
			valid: true,
		},
		{
			name:  "valid uuid v4",
			id:    "3cedb964-9fc5-4227-b04a-ae96fd4afb98",
			valid: true,
		},
		{
			name:  "invalid uuid",
			id:    "invalid-uuid",
			valid: false,
		},
		{
			name:  "empty string",
			id:    "",
			valid: false,
		},
	}

	// loop through tests
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := Validate(test.id)
			if test.valid {
				assert.NoError(t, err)
			} else {
				assert.Error(t, err)
			}
		})
	}
}
