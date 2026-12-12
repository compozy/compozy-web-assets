// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "1a610112f2d7ae5ca0a69cde6246fa344dcf369491a01963a71ee5d3bf3d7102"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "0faa2caa43385301f9208de83654667598427895"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
