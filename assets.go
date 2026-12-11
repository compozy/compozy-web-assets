// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "cbad3f2afdc812960b7b11070fcad1f714a83318a2749efada195f42d1894800"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "02d1470f588b45f8bc9ad512fc8a84b5d4b87c79"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
