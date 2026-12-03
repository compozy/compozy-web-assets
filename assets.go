// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "5a35af710dbf43538080cd589e8ac72b5f6f5b47d2298cbb391ce311645b3b66"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "423f3fd79fb08a0d77b9588142b953caa23ef584"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
