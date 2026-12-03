// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "ed152e87488b14ed3540ce7d694fa539609c252e285ecf088b1f883cf5856d0c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "c44f0c924c0736559440e77d77d88e87c5f21ed4"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
