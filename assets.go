// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "2a7b96de73fc92d423674cf3b97d20f779a475c60997588a0c0c463835532107"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "0a35ef99d1c892fa6f9ce7f13bcd41fd483e8a5b"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
