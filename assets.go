// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "abf52543d4812c9da06491ff0651e5a3c0f6f78523c2cdb3526a5d8d7b8d3d8e"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "98a30ba61abd580f37b91c8981c39a46a7eef8e5"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
