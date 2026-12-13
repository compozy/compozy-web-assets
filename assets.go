// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "9510d45807b39f1188b2f96f52c940ec4d8c0e983cd3bccfc1b873850e5087fe"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "da43c00d82730d2af167c6f26d2cf86ce086fea2"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
