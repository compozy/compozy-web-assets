// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "5451c0fbf17763c28ac03abdfaf439ca930daccb9d43dc84228439d2b110ec6a"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "728cacf2ad613ba199b2b7df3b589b8e2534ad87"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
