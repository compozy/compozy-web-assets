// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "c438c0aaaeb54605e8ebf906e992b862df98531c5018650151096ee2f318d405"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "1b8cc4b09fb481ddeda522d55dc64157253ca40a"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
