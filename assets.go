// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "4215cd562467eda4f13965b1e64c00704df6aa708688296646ca7cf65e2507f5"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "a3857fee4a1a132802aa268deadbe2930059b10d"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
