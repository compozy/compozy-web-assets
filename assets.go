// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "7d813ae5c7d53e4094174ee291d11ad0cba6b7d49eaab14630f9baeff87119e4"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "45508468817cc4bbea14737d18c9839b0175089e"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
