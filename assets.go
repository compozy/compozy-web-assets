// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "bb8aa73def43e7c20efc297ca676e3652b983673f4226989e1a1548c5c99ec42"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "f2f8470fe0751ab9f271560e444ff9c033744046"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
