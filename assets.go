// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "46f8dab656c32958322e1e1899e002458016f6c81543f96ceebebb0c5fa34b3a"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "1a0e92e7a826cb4a48b643e6292c20fd197cacfe"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
