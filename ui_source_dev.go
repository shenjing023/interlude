//go:build !nsgo_bundled

package main

import (
	"embed"
	"io/fs"
)

//go:embed nativeui/*.tsx nativeui/*.ts nativeui/components/*.tsx nativeui/player/*.tsx assets/LogoMark.png nsgo.yaml
var uiSourceEmbed embed.FS

var uiSource fs.FS = uiSourceEmbed
