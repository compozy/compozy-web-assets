// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "069e58ca5aee11a8fec9923e6b4883049ff8167ca5a22691825cf28bd4288e6b"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "57b1c427b5143f7e27827380633ccf11b750b52b"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
