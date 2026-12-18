// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "d491586a6a407892bcaf1e1f527824e8e8829703bc9d00108eb6b4fcc4713f99"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "0507faa4e7120ab4149c606b83247fdf4e7d68b6"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
