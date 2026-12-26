// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "25b315f1c47ec1e39d27d09b8802a60c04d7d272e085430e6ed849d31196fd6b"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "ec510c4b690369d8199bd8229444b8d275b2c99e"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
