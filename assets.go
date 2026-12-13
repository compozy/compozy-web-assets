// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "24b2fb0ca9693be4b8409e75d1fe562e296e0101fd1a86d056f9ac6891a0aea6"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "4679149e36b080f4c46aa2ef687f0fff4eb0ad24"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
