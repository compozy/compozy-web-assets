// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "24b2fb0ca9693be4b8409e75d1fe562e296e0101fd1a86d056f9ac6891a0aea6"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "392b43662a876a919919035ff7b622d9124b1194"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
