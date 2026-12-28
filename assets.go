// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "81796704ab8406096afe22e66d25c9b68993d1aefc75253eb2b42d8544214dbf"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "9eaabfe9cd07a326c1638d1dd8d9d3c518ea1821"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
