// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "6f4f239f4d7c883f8ddf580899d76067339bc10f04e883d9c9c5a6eeff50c21f"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "461bb0d755ef8fa78adae610799ce5ab5493a9c5"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
