// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "778e2c0a3b57b01b90b0cdaf88b77c220bba1247f3ead85cc46bb20bafa2b86a"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "fc214a701ee0fc312af6a7209d06b48bb400604a"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
