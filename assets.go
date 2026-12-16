// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "8f281b933763b1a444e8deb3bf3adcca98df1d091c1e457a523b2b26aaec7342"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "6f50e9aa574d868667163672c5745aa078bff588"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
