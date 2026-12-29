// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "46cf8ae49f50a8348dd7c4d61d0a31cf4e55cad3f7a85be191aba68f35c11080"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "ea324e9bec97dda51080a61329aef7b96d305d50"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
