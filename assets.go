// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "0fbff4929d3f06b8cdec7710ebfdc1020264cdb5f9adbec9e3745e4278345cba"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "017e5b79a85731243106700cce75b11df29bdc1e"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
