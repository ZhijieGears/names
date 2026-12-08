package main

import (
	"os"

	gearkit "github.com/ZhijieGears/gearkit/go"

	"github.com/ZhijieGears/names"
)

var version = "dev"

func main() {
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "names", Version: version, Manifest: names.Manifest, Open: names.Open,
	}, os.Args[1:], os.Stdout, os.Stderr))
}
