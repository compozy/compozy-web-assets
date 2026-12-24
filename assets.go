// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "2b0f59761b061189fa4b4f23c35898945873f71a4443ba9f88a17cc50080308d"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "7b9102385db395eeb7eaa8ca5fab845b4f0d5594"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
