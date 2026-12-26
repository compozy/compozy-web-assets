// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "bf752a192b1cee5b1c68a820de955f387477b35671acef5eb037f90a89550790"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "4a9cd0bfacdf0e0e1d44b5ac45466d592ad14f06"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
