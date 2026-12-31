// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "c713aa4813585c8e4bac90a965e71f3a3d00762cb7f40ef50eddf9b5f4f5f94b"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "c7f82f18ae1f760ed37800f2c8f9bccdde06dba4"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
