// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "99ca53e7239cd2ee7405d72717df89c633f93356ce9ca7fb38c10ba70769dcf5"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "c6f223118e362f8e3fd65da1ff7539e025e708ef"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
