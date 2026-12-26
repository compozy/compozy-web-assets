// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "ab962a54e948d79f168569844bac53d61243399ea84f868eaae93c627e5baf3c"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "0bd1b426bd9cb2750982b0fd61c2178fd74f811b"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
