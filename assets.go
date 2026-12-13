// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "b8c6b5d25baccf895a1594748970c2ecbee224cc1b4216a67587477b960c1dca"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d9fd508826b1658e762a1cbdd8d9b602b7a7a2ae"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
