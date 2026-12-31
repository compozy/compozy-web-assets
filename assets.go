// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "a917f7f577e239ad6b49d6b3d69e7d2ebd775008f3a6b44e04f9961cae5ecae9"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "12763ec16a64d3019d14a0287d0ab5481d0de141"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
