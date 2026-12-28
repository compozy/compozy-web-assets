// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "2e1b1d6b0a6ceebe3d0b39778acc8e7ec0e2f726f7151b6d8467984f3827f59f"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "5f13f8b888fa17daa92537fdc81acd0ab9f03c75"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
