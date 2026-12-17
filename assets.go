// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "dc29f8da24c47a7b46454d2444d5fec13c1354ef98147b2420803922587cbaac"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "557d2dabfae67a96939da0702ae34fcf7e7bdc00"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
