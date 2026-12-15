// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "3ce8cae46c7f295aa512baec8a87a725c45c26b98c3efc9e8db22f9aa9be05c4"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "f80f19f4a3030d484fde5e469b1f7ad2ef826dee"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
