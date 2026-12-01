// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "ed152e87488b14ed3540ce7d694fa539609c252e285ecf088b1f883cf5856d0c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "cf8b3f5d1dad23df3a58f69196f3f089d2a83c7d"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
