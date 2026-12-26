// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "0291c89048944cde90a030e9517a7ed402fef2e0491191d770c573ffdd3ec148"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "2b2b5a37c3e0e6c7a5cf2c2c9a0a45687624a04e"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
