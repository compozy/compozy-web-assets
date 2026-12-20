// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "0c85c690c04a3c2f432fcd144368ff34750e92493103ec74a174b65c900e4442"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "6cb9cbfec600f6ba9e3fb0691fb15c13b9207f36"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
