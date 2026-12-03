// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "502e15df277071e909d510eafbf1843a8cc55a8c7e25a61476e0b1a3548bb224"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "6b70f242ffedf0daafafdd83eb11397dc7716081"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
