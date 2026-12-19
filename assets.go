// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "0c6d1de65b22ffd308a1f6be6ecb554d8767aaed53f1927129351ecf1bcbfdb0"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "1eb17c593ec32ff8ee915b728672f77383dfe03d"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
