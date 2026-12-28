// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "2e98e160c929786f8834b1b312463a358bc6dd9abdfb3daeb96d78ba593d0700"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "17aa7baef37351e54cc805fcf05edb14b3fbc230"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
