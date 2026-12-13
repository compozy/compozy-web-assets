// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "584ffb562d38e962958acc435f9ebb12af0d57a0d17909ae4ca6e4a9e4fe7437"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d6cec42f3f48d7515ddc39073c9e866d0af99f98"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
