// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "389999d1e04216eb06f030db5a3f7102a5fcd6a2c35d0960d9e3cd695153f777"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "62cc83d6517a6289b177978889fef9eee7b6a009"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
