// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "8234ac5f6f4580f8b81af16193d6b92fcebadf2865dafedd4448bcd713848a99"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "50624cab2fb937a92547cec81445dd75cf619aee"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
