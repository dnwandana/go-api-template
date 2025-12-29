package utils

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// PasswordConfig holds the configuration for argon2 hashing
type PasswordConfig struct {
	time    uint32
	memory  uint32
	threads uint8
	keyLen  uint32
}

// config is the default configuration for password hashing
var config = &PasswordConfig{
	time:    1,
	memory:  64 * 1024,
	threads: 4,
	keyLen:  32,
}

// HashPassword hashes a password using argon2
func HashPassword(password string) (string, error) {
	// generate a random salt
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	// hash the password using argon2
	hash := argon2.IDKey([]byte(password), salt, config.time, config.memory, config.threads, config.keyLen)

	// encode salt and hash to base64
	b64Salt := base64.RawStdEncoding.EncodeToString(salt)
	b64Hash := base64.RawStdEncoding.EncodeToString(hash)

	// format the output string
	format := "$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s"
	full := fmt.Sprintf(format, argon2.Version, config.memory, config.time, config.threads, b64Salt, b64Hash)
	return full, nil
}

// VerifyPassword verifies a password against a hash
func VerifyPassword(password, hash string) (bool, error) {
	parts := strings.Split(hash, "$")
	// expected format: $argon2id$v=19$m=65536,t=1,p=4$salt$hash

	if len(parts) != 6 {
		return false, nil // invalid hash format
	}

	if parts[1] != "argon2id" {
		return false, nil
	}

	var memory, time uint32
	var threads uint8
	// parse memory, time, and threads from the hash string
	_, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memory, &time, &threads)
	if err != nil {
		return false, err
	}

	// decode the salt
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, err
	}

	// decode the hash
	decodedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, err
	}

	keyLen := uint32(len(decodedHash))

	// compute the hash of the password using the parameters from the hash string
	comparisonHash := argon2.IDKey([]byte(password), salt, time, memory, threads, keyLen)

	if len(comparisonHash) != len(decodedHash) {
		return false, nil
	}

	// compare the computed hash with the stored hash using constant time comparison
	if subtle.ConstantTimeCompare(comparisonHash, decodedHash) == 1 {
		return true, nil
	}

	return false, nil
}
