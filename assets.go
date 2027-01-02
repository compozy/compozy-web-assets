// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "cb047da7fcb363ccb932cefc80c1303150bb7a030e780f848b74a2c155773444"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "f1ddfcb7118ff3dc4f4857dda5f3c3175578c330"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
