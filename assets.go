// Package webassets embeds the production CompozyOS web UI bundle.
package webassets

import "embed"

// DistDir is the root directory embedded in DistFS.
const DistDir = "dist"

const (
	BuildDigest = "c1c25edfa5d3f060c422ffee963c67a441e25be7935d664791dd8eb419a0b8ce"
	SourceRepository = "github.com/compozy/compozy"
	SourceCommit = "b39ce42daadeaf9c05ee0423ec964073ef0d3ac2"
)

// DistFS embeds the generated production CompozyOS web UI bundle.
//
//go:embed all:dist
var DistFS embed.FS
