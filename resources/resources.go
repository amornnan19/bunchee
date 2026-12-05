package resources

import (
	"embed"
	"io/fs"
)

//go:embed views
var files embed.FS

var Views, _ = fs.Sub(files, "views")

// Fonts holds the Sarabun woff2 files that printed documents embed, with their licence.
//
//go:embed fonts
var Fonts embed.FS
