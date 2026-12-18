// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "10c5425d681684de555ccb78c595abe18cebc10b03bfcb0653c2265e924569cf"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "e4b85b637ba9bcfb0a4e448a4348c28af86a21b6"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
