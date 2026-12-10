// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "847023be31fec9000c44a937fc596239520aab65a409f1535e9e79a5541b03c8"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "42ce4f0494afea84d73249b60c25ad6fd6ce9760"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
