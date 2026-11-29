// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "3d80695889c33b88c2e69be0a33c7e037aa692c327d4d8ef1aba64a5ce8ff9a5"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "aaeabff2c3be9480e32598a302dcba38f12d5265"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
