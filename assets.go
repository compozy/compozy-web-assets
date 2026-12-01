// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "ed152e87488b14ed3540ce7d694fa539609c252e285ecf088b1f883cf5856d0c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "7cf4e39049c85d7f0e19e65ea1546ab430738bf8"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
