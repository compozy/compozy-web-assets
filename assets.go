// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "2e1b1d6b0a6ceebe3d0b39778acc8e7ec0e2f726f7151b6d8467984f3827f59f"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "6fed177309c9e00aa67683d7d3e8871b4f281551"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
