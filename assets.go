// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "b49803f7c38708ec160b5ac80157e68456cab144c46e9ea70ba04cd08fb0f4c4"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "af4b623c3449442e9024fb088cbfb0f5f562c215"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
