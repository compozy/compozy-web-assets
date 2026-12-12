// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "4af3bbe5b2dd0448d1b10633d44afb3493ebc70bee84250908af63f1dd49208f"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "1cbad13c67ceddaa3b231727866b399d35f03091"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
