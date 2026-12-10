package storage

import (
	"fmt"
	"regexp"
	"strings"
)

var diskNamePattern = regexp.MustCompile(`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`)

func normalizePath(name string) (string, error) {
	if name == "" || strings.HasPrefix(name, "/") || strings.ContainsAny(name, "\\\x00?#") {
		return "", fmt.Errorf("%w: %q", ErrInvalidPath, name)
	}
	for _, part := range strings.Split(name, "/") {
		if part == "" || part == "." || part == ".." || strings.Contains(part, ":") ||
			strings.HasSuffix(part, ".") || strings.HasSuffix(part, " ") {
			return "", fmt.Errorf("%w: %q", ErrInvalidPath, name)
		}
	}
	return name, nil
}

func normalizePrefix(value string) (string, error) {
	value = strings.Trim(value, "/")
	if value == "" {
		return "", nil
	}
	return normalizePath(value)
}

func NormalizePath(name string) (string, error) {
	if strings.Contains(name, "://") {
		return "", fmt.Errorf("%w: protocol prefixes are not allowed", ErrInvalidPath)
	}
	return normalizePath(name)
}
