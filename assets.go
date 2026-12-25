// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "f72cd5690ff62d9f2d1344dec51419b1ac8fb72a8813c0d39ffc64213e0e662c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "64d940285fc3cd1dec9369734a5d65f70485ad6b"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
