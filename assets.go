// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "b8d27a11d175ca5c333478204446ebe3348b9227ae558a60baab9d600eebcffe"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d63409a33f43ed6209cfd8ef83b9ee231fec8ab9"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
