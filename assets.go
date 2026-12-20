// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "f3c1f1aefbc07c41a744e94e47587f073f20cccba8e60f6686794a0795be357c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "85071c764c10ca2da91cfe0354908ab046040243"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
