// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "9d8cb8b997402a8b6aff25c8d5ffa9a4884f91a0e7e627be13a647bba41789a0"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "191221e336595cca11abbfba28d6bf0e6dda49f3"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
