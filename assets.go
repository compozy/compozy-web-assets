// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "3e788674d116f6a7f53a3cf5c378d54bb8f7169ad69fe8dbf093e362a7e36afe"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d6178d32852577870f0466a80117895e4b83b326"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
