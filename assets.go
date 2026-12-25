// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "083ab946fa3ec8f2b3a0a7d88a55ad02fbc65fa29109f18af792cbacb180f7b6"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "65d4f3cde1a7be7b89f0a78dfa91cf9da1bcc0c9"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
