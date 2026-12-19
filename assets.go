// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "e1c38ffb5fd43c3d236f7c9254754a102533529f76e0328dad89422d44218aa2"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "4970f2f5ba80690cf0e6d3ab3306bd6c7e51074c"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
