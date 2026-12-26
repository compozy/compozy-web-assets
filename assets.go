// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "93d2af4d15d50dc2334aeaa52ac0d2554916a9499290c2737b052b0818aa8a10"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "af01dff0cf0b6b1c7754396f2eec42d40448cb2a"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
