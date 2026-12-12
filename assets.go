// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "232a4fe0a37e30e37278867f0b17414f9e3878741b83de791f730b8e8eda4b0e"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "5b9d1de13a9dc493c6c74759178dd7c33d8f85e1"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
