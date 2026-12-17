// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "22221eedf517a650f5d5f6d24da6497ddb59a1089957fc3fc31b8021271dede0"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d6e3d5bac7e17fc65d9ec609df6653f55c6d0c2e"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
