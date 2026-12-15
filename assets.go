// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "dab2b3a2a712da562e0b5f6a9cb47bc888bbe3fec2508374fcd2808d08c96859"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "b9d7d59164a395e01845f142dca7ed6c72b14f92"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
