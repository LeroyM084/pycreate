package project

import (
	"errors"
	"regexp"
)

// ErrInvalidName is returned when a project name fails validation.
var ErrInvalidName = errors.New("invalid project name")

// nameRegexp constrains project names to safe characters for filesystem and
// Python package naming: must start with a letter, then letters, digits,
// underscores or hyphens, up to 64 characters.
var nameRegexp = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]{0,63}$`)

// ValidateName returns nil when name is a safe project name, ErrInvalidName
// otherwise. It rejects path traversal and unusual characters.
func ValidateName(name string) error {
	if !nameRegexp.MatchString(name) {
		return ErrInvalidName
	}
	return nil
}
