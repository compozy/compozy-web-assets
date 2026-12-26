// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "6ec7b8fc037e927978a2efd337a0ba71dd62ba3ed4f36f7a7563f5e6c7a24cfc"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "bb13c32a526732fc4da95e214e843e6c35cfbc02"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
