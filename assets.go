// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "4139c5ed29388cd8f1356b08320eb190221e1bb039ecbe6a18e0ba6de704903e"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "278c44594a052192e3ec05b32c3b3b98d7154355"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
