// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "3ce8cae46c7f295aa512baec8a87a725c45c26b98c3efc9e8db22f9aa9be05c4"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "8c4faa35009952733d5b28edaf0a68d8683afa7a"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
