// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "f6c6e05448b19c4bfc6bd48d11254f9fc6e4d9b5c9ee7e7a35bd7b5c336700d8"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "700945ee8c4dd7af91e952b818bfd53d3d3ca9d1"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
