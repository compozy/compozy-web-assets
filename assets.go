// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "a61a0b687bb59fa756964e141a019059b4acff7924dc5f5a20733e4f47373e71"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "0f90541acebcbe5db47f417695f4f49bebceacbc"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
