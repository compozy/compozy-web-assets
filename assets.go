// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "265b3be28ad25d82a382928e337c584d9e920e9a069d154173bdfe14851dbc06"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "f438f95d5ae80b68e476b2a3640cc7d2239da111"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
