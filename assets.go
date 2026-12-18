// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "54cbe8899285bb216131dc7a620b3ae0ff1c230c112bec5434b926ed61a87287"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "2b28dcf84d8cba5e566fca27d859cbf9443fbf66"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
