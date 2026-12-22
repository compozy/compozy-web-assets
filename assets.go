// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "58eb1b3a9f44068c36c87a28531f289685cad4eb2267af0e0b0a7162991ff9de"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "788b788f966255543bca98ba6c4b477ef794ea58"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
