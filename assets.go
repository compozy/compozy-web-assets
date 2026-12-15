// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "b4a2354e8557d26e223deed8f9905a8db00560e6dfbd29a1c82cb07da67727b8"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "20a10be960af546ea9925d807e5209943d42f9e2"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
