// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "70b47e1e06d0c64e51c00f315cd5a220921cb077e61affd862210d26389e315c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "58d74cc059f8b72683984fdb79d4d293b6cf068a"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
