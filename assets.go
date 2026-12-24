// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "b5dfbdcda54498daa2ab20a485d258bfb0a0bf52f31bfb03e1662e09c12e156d"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "d8cd13bf8d9e2fb1f0a89f13ef98987035d2a795"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
