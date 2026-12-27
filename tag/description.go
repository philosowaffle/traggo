package tag

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const maxDescriptionLength = 255

func normalizeDescription(description *string) (string, error) {
	if description == nil {
		return "", nil
	}
	trimmed := strings.TrimSpace(*description)
	if utf8.RuneCountInString(trimmed) > maxDescriptionLength {
		return "", fmt.Errorf("tag description must not be longer than %d characters", maxDescriptionLength)
	}
	return trimmed, nil
}
