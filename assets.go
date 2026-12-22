// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "9244f937f6838e85113ea0f39c1a068a9428b7cbfa9bca939aff9571b964d9e4"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "9faa956fd9a4138f4b580266283d1d51e867ccf8"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
