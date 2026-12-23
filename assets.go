// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "6ee8aaad868cb08f2c4a504520f43dac8f00d53b2ec077adb426d85a31d20b36"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "1403e2b0a8bbcda54bbebd63bab613d716c9a6de"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
