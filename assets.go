// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "901631592b5425e0fa8790edb64b3ea0ac84b24183782af50a0f3ebb76048933"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "28858c70b31699ab2fbe4c3c6c9211937b4fc1a5"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
