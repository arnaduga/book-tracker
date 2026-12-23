// Package web embeds the static front-end into the binary.
package web

import "embed"

//go:embed all:static
var Files embed.FS
