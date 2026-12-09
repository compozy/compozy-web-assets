// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "a10a9a008035d47cb9ef90af80e94c5388e22bb431fec76ce390e32a48fec23e"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "b6411296bc30a973b664a94c55f3cb054ad946fa"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
