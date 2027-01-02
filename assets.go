// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "49238fe940813d9f2653d6d34bbbd75a8605ecb491a1c1b28e3b30e83a97b31a"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "4870c9bd1796d816e34af20f8a08ef1395a9c9ad"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
