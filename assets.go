// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "602da0ee9f429a50e204d0b64c8c84af2e3d56b591d2a4e307d1b6587993b5a1"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "ed34f78cd0b9c8f8c2ae5390e40b850a7451947b"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
