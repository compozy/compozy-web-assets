// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "3021010d3d96d966ae4a2a5ce5fb30943d345ff5fb5221bfc62baa29788b9b86"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "1b900d0edfa9bf3e65920d35421f180c4850e2eb"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
