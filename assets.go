// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "b07a486e7671393d4fbbdd3b1ae94f87bba0fa1260638ea39cf22324876349d1"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "08f8593c648203758bf821f15be8ab729290b281"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
