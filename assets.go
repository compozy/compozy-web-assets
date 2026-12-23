// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "6ec39ddfba1bbf84a9121c7f21404fcd797a9e6b306e07258d3cc968f0123a6c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "f97b4e14bde0ff4d196527b2c4154227803b8563"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
