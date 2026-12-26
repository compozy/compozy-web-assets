// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "ce72b7a5923d2647da3e5403feddc3fb0322d5358f8c1cf03da0fe22da3765b6"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "242cb962f41fb58a0af18bfb1832678436cc04c4"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
