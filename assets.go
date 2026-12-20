// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "0c14bc7d90eeba43e244d4affe4a9a7fd0caa5161023bc72c5743cf1d78e21fe"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "845bc379279d6aabdd43e98b0b339b3d01c60fca"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
