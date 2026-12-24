package assets

import "embed"

// Files contains the image overlays used by the transformations.
//
//go:embed transform/*.png
var Files embed.FS
