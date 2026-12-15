// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "6becc37eed0550e78c35d73031f159d846f775143bf74f194411161a1436d11c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "9f679dc1f7854ad4e71efb5c75f869bb16334a65"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
