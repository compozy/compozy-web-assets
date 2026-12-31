// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "fbfd05b93fb9b512edbd334ad1fa42b0b093c38cb4edcbbfebd2e3272d9a1f55"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "aa2dcbc554b435af850820d0094787f30f91ee7d"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
