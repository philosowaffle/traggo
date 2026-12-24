//go:build !ui

package ui

import (
	"embed"
	"io/fs"
)

//go:embed placeholder
var placeholderDir embed.FS
var buildDir, _ = fs.Sub(placeholderDir, "placeholder")

// embedded is false when only the placeholder UI is compiled in.
const embedded = false
