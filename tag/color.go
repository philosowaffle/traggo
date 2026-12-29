package tag

import (
	"fmt"
	"regexp"
	"strings"
)

var hexColor = regexp.MustCompile(`^#(?:[0-9a-f]{3}|[0-9a-f]{6})$`)

func normalizeColor(color string) (string, error) {
	c := strings.ToLower(strings.TrimSpace(color))
	if !hexColor.MatchString(c) {
		return "", fmt.Errorf("tag color must be a hex color like #1a2b3c")
	}
	return c, nil
}
