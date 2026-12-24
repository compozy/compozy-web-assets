// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "de6f3d6a5498d8d3b10c102b67948ae3302e441481cb54d8f44aff60355e9540"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "0807f002219452a1cb14dfe6de02f2f3ba2012fa"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
