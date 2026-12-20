// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "1460d634a69caf9b9def22c6053e18523a0df46ecaad3490087f18c5952cfb3a"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "7efb91adf0a24b343b7d01602ddeb79af60f6bc2"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
