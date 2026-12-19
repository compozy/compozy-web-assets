// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "0f6acca5223000390430eb7e35796e4a2bc752324cc6f68e08e8a4a409df0703"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "cf0154996e06ca740180e559098b3f9d42c4738f"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
