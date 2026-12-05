package ui

import (
	"encoding/json"
	"io/fs"
	"sync"
	"syncmaid/internal/buildinfo"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
)

// Assets supplies embedded locale catalogs, icons, and manifest metadata from package main.
type Assets struct {
	Locales  fs.FS  // FS containing "locales/*.json"
	Icons    fs.FS  // FS containing "assets/porcelain-icons/*.svg"
	AppIcon  []byte // assets/syncmaid.png
	MygoJSON []byte // mygo.json
}

var (
	initAssetsOnce sync.Once

	languageFiles fs.FS
	messages      *i18n.Catalog

	porcelainIcons   fs.FS
	porcelainAppIcon []byte
	maidAvatar       *ui.Bitmap
	porcelainGlyphs  map[string]*ui.SVG

	appMetadata []byte
	appBuild    buildinfo.Info
	appVersion  string
)

// InitAssets initializes embedded UI resources and metadata once before rendering or startup.
func InitAssets(a Assets) {
	initAssetsOnce.Do(func() {
		languageFiles = a.Locales
		files, err := fs.Sub(a.Locales, "locales")
		if err != nil {
			panic(err)
		}
		catalog, err := i18n.NewCatalog(files, "en")
		if err != nil {
			panic(err)
		}
		i18n.Register(catalog)
		messages = catalog

		porcelainIcons = a.Icons
		porcelainAppIcon = a.AppIcon
		if bmp, err := ui.DecodeBitmap(a.AppIcon); err == nil {
			maidAvatar = bmp
		}

		names := map[string]string{
			"♢":      "pencil",
			"▷":      "play",
			"⌄":      "chevron-down",
			"up":     "arrow-up",
			"›":      "chevron-right",
			"＋":      "plus",
			"⚙":      "settings",
			"menu":   "menu",
			"□":      "folder",
			"■":      "circle-stop",
			"×":      "close",
			"⌫":      "trash-2",
			"sync":   "refresh-cw",
			"move":   "split",
			"manual": "mouse-pointer-click",
			"clock":  "clock",
			"eye":    "eye",
			"filter": "funnel",
			"copy":   "copy",
			"check":  "check",
			"help":   "help-circle",
		}
		glyphs := make(map[string]*ui.SVG, len(names))
		for key, name := range names {
			data, err := fs.ReadFile(a.Icons, "assets/porcelain-icons/"+name+".svg")
			if err != nil {
				panic(err)
			}
			glyphs[key] = ui.MustParseSVG(data)
		}
		porcelainGlyphs = glyphs

		appMetadata = a.MygoJSON
		var metadata struct{ Version string }
		if err := json.Unmarshal(a.MygoJSON, &metadata); err != nil {
			panic(err)
		}
		appBuild = buildinfo.Resolve(metadata.Version)
		appVersion = appBuild.Display()
	})
}
