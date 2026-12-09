// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "8e64fef4f2398cd38061fcab3d5f96d9592409952c48ec9fa3b24147b7600626"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "41557f104db69dc97e01967b55304b310585c68b"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
