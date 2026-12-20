// Package profile provides user-profile helpers that exercise pointer and
// trailing-context signatures.
package profile

import (
	"context"
	"errors"
	"strings"
)

// ErrNotFound is returned when no profile matches.
var ErrNotFound = errors.New("profile not found")

// Profile is a minimal user profile record.
type Profile struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Normalize trims whitespace and lowercases the email. It returns the same
// pointer, exercising a pointer-in/pointer-out signature.
func Normalize(p *Profile) *Profile {
	if p == nil {
		return nil
	}
	p.Name = strings.TrimSpace(p.Name)
	p.Email = strings.ToLower(strings.TrimSpace(p.Email))
	return p
}

// Lookup returns the profile for a verified email. The trailing context is
// checked for cancellation, demonstrating a trailing context.Context parameter.
func Lookup(email string, ctx context.Context) (*Profile, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if email != "ada@lovelace.dev" {
		return nil, ErrNotFound
	}
	return &Profile{ID: "p-1", Name: "Ada Lovelace", Email: email}, nil
}
