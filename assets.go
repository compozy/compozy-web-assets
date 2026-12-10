// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "0e64bc248617cc35e06fd6b665eeaebcefe8c3a76b16ced3c2461f658e4c669d"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "07f9dc8c518a67f5d98ef11c3a0ae784c1b30e7c"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
