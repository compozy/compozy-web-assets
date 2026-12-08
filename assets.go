// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "9b8d51d0b6dd079318972e93e03e26da22bcb6b52bbaa4540c8a1b10b304b1c3"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d12e008b5f1d00885ee087018e9df1edddb61ba7"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
