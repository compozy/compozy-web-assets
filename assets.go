// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "de6f3d6a5498d8d3b10c102b67948ae3302e441481cb54d8f44aff60355e9540"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "cdc1c363c6d9cd3702b8b86a9959015e18fa40cc"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
