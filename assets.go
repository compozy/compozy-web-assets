// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "d463efa87bddd217bbe4fe73f8cb6d77900aeb0eb85b4c6c600dba6fbf8411ff"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "8b73d23ff177331937be265918f3a4a172f835e9"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
