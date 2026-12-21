// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "351c6e4338ddda92855fd28e0d70b5793795e3ea39d6e1a125beb24d4642446a"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "3861124b14ff2b65a268b094ab31e3f175fe402a"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
