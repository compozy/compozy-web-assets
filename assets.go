// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "43502c92f716450d1e729f60bff0cff87eed70f988698e8563418519f28e190e"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "f2b31fb75e356ae22f3911a66e32240f47c8d98b"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
