//go:build ui

package ui

import (
	"embed"
	"io/fs"
)

//go:embed build
var uiDir embed.FS
var buildDir, _ = fs.Sub(uiDir, "build")

// embedded is true when the real UI is compiled in; missing assets are fatal.
const embedded = true
