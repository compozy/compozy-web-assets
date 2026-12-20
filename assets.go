// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "ebb4e89919b6b22c323f89c61fa01d8edc96a69957aa68b0c229bd3727b7e5c5"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "e053a0303e9647a060feb470071aa938814dff09"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
