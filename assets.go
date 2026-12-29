// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "3e768a3aa2bbef64f57c303f471d8a46a9c9e8340081deb76fae525f657ed2a5"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d55d279ac896137f101f509c94e8bbef924395e2"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
