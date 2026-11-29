// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "ff9d078ea01d5843fc75304926c7e1a3501d74487b21a1d019bec8663ca1896a"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "e72a1e06819acc8ca2429fc40667f9f101e7b323"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
