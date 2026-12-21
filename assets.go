// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "1bfa98ba5f788fed04bdb3dc13e67a8ffa20cdeadbfbe2562379d67c3d447c7c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d92bb5b94fd02acbb37de6a5a859254018569ab2"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
