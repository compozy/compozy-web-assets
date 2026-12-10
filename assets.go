// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "cbad3f2afdc812960b7b11070fcad1f714a83318a2749efada195f42d1894800"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "3e415d67dda56ac1a0cd4526e70f26f49a867ed1"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
