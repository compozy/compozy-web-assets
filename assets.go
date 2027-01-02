// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "6db6b0c23490937453d07e60db7ba0516d59c4cdfe58d87a1061c1a17b64e1a1"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "71395bf19758ed658b713255974f39b90c0c25ab"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
