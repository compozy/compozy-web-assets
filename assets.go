// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "8f281b933763b1a444e8deb3bf3adcca98df1d091c1e457a523b2b26aaec7342"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "b66e047cc2bb07f4c7a7caa799c1142884002ede"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
