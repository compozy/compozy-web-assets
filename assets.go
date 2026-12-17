// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "c0e761e99513b9def288692e67300124e4050b0cc9969c7bd6c3f56b08c858ab"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "eade2ba1bcc68bf6b0cb836aa29c5567e073c1ca"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
