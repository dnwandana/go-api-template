package utils

import (
	"github.com/google/uuid"
)

// NewUUID generates a new random UUID v4 string
func NewUUID() (string, error) {
	newUUID, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	return newUUID.String(), nil
}
