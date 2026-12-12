// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "232a4fe0a37e30e37278867f0b17414f9e3878741b83de791f730b8e8eda4b0e"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d93b89a7f8ec7e80bae2b4548328d38a82c84bce"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
