// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "08766d48243cba5d3ec84f57ff7b7ae22795f5cf990c02d8a23a85e0b72a180a"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "0946f9a7ae6d48d576d3d06600365d168594cab2"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
