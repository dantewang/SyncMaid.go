package main

import (
	"os"
	"syncmaid/internal/ui"
)

func main() {
	os.Exit(ui.Main(embeddedAssets()))
}
