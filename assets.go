// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "3ce8cae46c7f295aa512baec8a87a725c45c26b98c3efc9e8db22f9aa9be05c4"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "0e174a434792b8cf4ed81a39895c9c89e3f4b31a"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
