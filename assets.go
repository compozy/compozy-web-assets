// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "1ad0614f0d8e70a7ebe8f3f330bcd106d3771db5dbf317322a0d2977bc8b8680"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "aca1235e32807bcf0cb384271eb7c9b61df8f209"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
