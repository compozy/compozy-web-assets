// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "544b488e9ee22a82fffcb67fa995942ae6464e344dff533be9330dd247ddcfa2"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "59b13ebb445cf07e66ffc9f18fbbe8dd5701ba4a"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
