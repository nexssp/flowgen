// Package semver provides small helpers for working with semantic versions.
package semver

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// ErrInvalid reports an unparseable semantic version.
var ErrInvalid = errors.New("invalid semantic version")

// Split breaks a semantic version into its numeric components. It returns
// three values plus an error, which nflowgen flattens into a single response
// struct with fields Value0, Value1, and Value2.
func Split(v string) (major, minor, patch int, err error) {
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("%w: %q", ErrInvalid, v)
	}
	var values [3]int
	for i, part := range parts {
		n, convErr := strconv.Atoi(part)
		if convErr != nil || n < 0 {
			return 0, 0, 0, fmt.Errorf("%w: %q", ErrInvalid, v)
		}
		values[i] = n
	}
	return values[0], values[1], values[2], nil
}

// Bump increments the patch component of a semantic version.
func Bump(v string) (string, error) {
	major, minor, patch, err := Split(v)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%d.%d.%d", major, minor, patch+1), nil
}
