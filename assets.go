// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "4215cd562467eda4f13965b1e64c00704df6aa708688296646ca7cf65e2507f5"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "4178b45a83ea4748c93ec3a12499a9c8da292f91"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
