// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "43c482c20df0c4d6c4e178a282e8a9bbfc81c8339b38556825edcdde27250323"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "dfacee8c215cfb791b1bc372b4d351330667fb5f"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
