// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "3d80695889c33b88c2e69be0a33c7e037aa692c327d4d8ef1aba64a5ce8ff9a5"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "8e770c727fd0483ea104c611e1dd70dcbd67c1ac"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
