// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "eee7bdb4af5956974949ab1cda2d9d6c97c31e232eb87be85a4410f72445bf6c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "330c8b8952d3aeb3297acfb4be6400e98007284f"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
