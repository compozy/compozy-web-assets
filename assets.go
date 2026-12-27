// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "dfc6745d96d790c1349f164b46b28b3492a0f82504efa8ae0c3815be6c686a38"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d352722f4bd98eedc5df24b372fed7b947a61320"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
