// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "ce4ae2a37470c7ed0f0be5eaa9c00b94e6178c7b4c50d8ec191b839d54e70828"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "e279b12430371f148cf2aabba43b5850507956f8"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
