// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "06eb683d07fda3517e4071e6530d4af757b3b9dc522f699c253817c48227603c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "e4727eea2539281f672cce7df17746e691019a79"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
