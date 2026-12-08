package main

import (
	"os"

	"github.com/ZhijieGears/address"
	gearkit "github.com/ZhijieGears/gearkit/go"
	"github.com/ZhijieGears/identifier/v3"
	"github.com/ZhijieGears/lexical"

	"github.com/ZhijieGears/names"
)

var version = "dev"

func main() {
	os.Exit(gearkit.Main(gearkit.Gear{
		Name: "names", Version: version, Manifest: names.Manifest, Open: names.Open,
		Needs: map[string][]byte{"lexical": lexical.Manifest, "address": address.Manifest, "identifier": identifier.Manifest},
	}, os.Args[1:], os.Stdout, os.Stderr))
}
