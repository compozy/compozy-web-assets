// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "64d6962f44e288a01e9bc05334344c909cfd1cee2798855b5dab379f04a6dcba"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "37c3e366a7c9b430fc8c66a1fac907680dff4d5e"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
