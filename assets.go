// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "b4a2354e8557d26e223deed8f9905a8db00560e6dfbd29a1c82cb07da67727b8"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "475b37a444318f0406f7f4b6c2b183301797bea8"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
