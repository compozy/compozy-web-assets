// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "c69830e2d44959917f8147a66a7f6f58f8e6a0b969326f7f5500bf71d1b263b6"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "0bb418d5254305959b23e773fc7857d62ca046e4"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
