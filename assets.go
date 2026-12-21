// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "17629392ecffda6c5296cf70c12b095253dec27311811ae49c0d4cff012f72a3"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "96c0547625c63ac06a599ff22c98e576813e7b61"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
