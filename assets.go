// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "f72cd5690ff62d9f2d1344dec51419b1ac8fb72a8813c0d39ffc64213e0e662c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "fde627831f6682c8182b3a7b04603f1e7a9ae683"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
