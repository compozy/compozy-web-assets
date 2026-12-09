// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "ada3d348c8c573e87cb43ba621c4a08234867d6341983402e4f750173717691d"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "99cfffe669f2b1e769fd9fd2261a0db7d80ee59c"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
