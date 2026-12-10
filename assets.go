// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "4bcbd06aa07fa42a426ad66ed74cc25974eb88d565f99b6de22673e5dad5ca31"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "eb00be3e81f7f023f34933a4c17f77478bf5a9ae"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
