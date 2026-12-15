// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "6becc37eed0550e78c35d73031f159d846f775143bf74f194411161a1436d11c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "f72c1a785f6c03ef23b86a81bbfefd687e3727a4"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
