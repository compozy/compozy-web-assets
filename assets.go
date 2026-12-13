// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "24b2fb0ca9693be4b8409e75d1fe562e296e0101fd1a86d056f9ac6891a0aea6"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "984673a565fd1327f6c46ea94d9c02da6a556213"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
