// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "49238fe940813d9f2653d6d34bbbd75a8605ecb491a1c1b28e3b30e83a97b31a"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d43ad47c0e439a10e626f996aa5aab2099c2b045"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
