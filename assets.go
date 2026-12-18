// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "e333724f679e8c5ee6298939a1f5e1b3dec1443815ea79ac93e69b2504ce3fbc"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "c9d904dd754a1996ea800869cedc631be5ea1d2e"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
