// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "9244f937f6838e85113ea0f39c1a068a9428b7cbfa9bca939aff9571b964d9e4"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "b756ed591375e39fbdb3ec718ec0223ba4f3d58b"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
