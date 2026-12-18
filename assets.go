// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "34e6738f813541f9ffe36ee6ab81675b673bfa8bd952f5ee8dd65f5daddb978a"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "9e2d13f22c84e627a035b2ef716a7c7cb43da83a"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
