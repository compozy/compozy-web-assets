// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "e32eeb62ff84dc227b59644d74309776649c74a81134b8b7ca71d3ee9778c664"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "2e9412e20bf242f0a3e8a25c01876807b300d615"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
