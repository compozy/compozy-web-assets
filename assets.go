// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "0e64bc248617cc35e06fd6b665eeaebcefe8c3a76b16ced3c2461f658e4c669d"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d24526ee2d43f5ce169d73fc68e4ca178800b8dc"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
