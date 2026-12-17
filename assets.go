// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "5e59564263a11f7c0d8d1e9d624e68ed5e8c7313e3fba3b1b4b432968d6888e5"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "20cd27538d22e1ae5215e6d4ffd0ca67056bb3c4"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
