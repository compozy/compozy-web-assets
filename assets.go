// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "ef353ed3936c866a0ae85f2aa5d52e4c5a458f7bd31ab5acba4730937eff2827"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "e3e88f0cd5628046ba9fb190740e7350428eb397"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
