// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "7b114a2fef9f4541442ee4214e0825ab0d929a11514595faa9caff9779cfb291"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "f0f1b0016a4292c187dc60c8d16d6882e3b66531"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
