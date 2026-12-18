// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "19c8bcd30b4690d80f61a7f54535132b889d13e7cf4ce2c614f3497cf6b99817"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "ef30d59efb4c087f5c642e5ddbe359f5cd5cf5b2"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
