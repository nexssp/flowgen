// Package ids provides secure token generation and fingerprinting helpers.
package ids

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"strings"
)

// NewToken returns a cryptographically random URL-safe token.
func NewToken() (string, error) {
	buf := make([]byte, 18)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}

// Hash returns the hex SHA-256 digest of value.
func Hash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return fmt.Sprintf("%x", sum)
}

// Fingerprint returns a stable hex digest derived from an ordered list of parts.
func Fingerprint(parts []string) string {
	return Hash(strings.Join(parts, "\x00"))
}
