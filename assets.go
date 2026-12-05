package main

import (
	"embed"
	"syncmaid/internal/ui"
)

//go:embed locales/*.json
var localeFiles embed.FS

//go:embed assets/porcelain-icons/*.svg assets/porcelain-icons/LICENSE
var iconFiles embed.FS

//go:embed assets/syncmaid.png
var appIcon []byte

//go:embed mygo.json
var appManifest []byte

func embeddedAssets() ui.Assets {
	return ui.Assets{
		Locales:  localeFiles,
		Icons:    iconFiles,
		AppIcon:  appIcon,
		MygoJSON: appManifest,
	}
}
