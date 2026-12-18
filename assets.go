// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "af1a5705d1f7f2773801f38ed1c29262a5471a62c95d062b9f6c03fac718b0d5"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "ab7be3866c820471f6d5b48913dba3498836b6d2"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
