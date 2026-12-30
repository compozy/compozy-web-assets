// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "08766d48243cba5d3ec84f57ff7b7ae22795f5cf990c02d8a23a85e0b72a180a"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "be9f7c31f1b1970c663216369ecb400795ff9fd4"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
