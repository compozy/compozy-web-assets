// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "cb51727b0a05b1c46ea01e2e6896ea050d5063fe8378806f8fcb0380ebb46b51"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "c3b9a122d8d238181642d1305d2171596051d563"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
