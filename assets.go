// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "bb8aa73def43e7c20efc297ca676e3652b983673f4226989e1a1548c5c99ec42"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "b08a0039e44d66ec58e878231f0cd7cd5ca0f3db"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
