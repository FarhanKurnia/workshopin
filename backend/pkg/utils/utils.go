package utils

import (
	"regexp"
	"strings"

	"github.com/google/uuid"
)

// nonAlphanumericRegex matches any character that is not a lowercase letter,
// digit, or hyphen, used for slug sanitization.
var nonAlphanumericRegex = regexp.MustCompile(`[^a-z0-9-]+`)

// multipleHyphensRegex matches consecutive hyphens.
var multipleHyphensRegex = regexp.MustCompile(`-{2,}`)

// GenerateUUID returns a new random UUID string.
func GenerateUUID() string {
	return uuid.New().String()
}

// GenerateSlug converts a string into a URL-friendly slug.
// It lowercases the input, replaces spaces with hyphens,
// removes special characters, and collapses consecutive hyphens.
func GenerateSlug(s string) string {
	s = strings.ToLower(s)
	s = strings.ReplaceAll(s, " ", "-")
	s = nonAlphanumericRegex.ReplaceAllString(s, "")
	s = multipleHyphensRegex.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")

	return s
}
