// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "4a29b5df0e335214588bf3dc167bdba03a25504b75b16daac209e77c365ad0dd"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "cccf228f5654bbfbc96930e8e63800b0633971bc"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
