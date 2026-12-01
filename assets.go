// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "5718ae1c4c7116af5122997d94606e18109968cc313e64d80dcf0ccfef885804"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "8409076ac0870df825d4f645709403c684d17280"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
