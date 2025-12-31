package utils

import (
	"github.com/google/uuid"
)

// NewUUID generate a new random UUID v4
func NewUUID() (string, error) {
	newUUID, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	return newUUID.String(), nil
}

// Validate validate a UUID
func Validate(id string) error {
	return uuid.Validate(id)
}
