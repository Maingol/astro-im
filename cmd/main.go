package main

import (
	"gitee.com/starlink-world/astro-im/pkg/version"
	"github.com/urfave/cli/v2"
	"os"
)

func main() {
	app := &cli.App{
		Name:                   "Astro-IM Service",
		Version:                version.FormatVersion(),
		UseShortOptionHandling: true,
		Flags:                  RootFlags,
		Action:                 appRun,
	}

	err := app.Run(os.Args)
	if err != nil {
		panic("Cross Service setup failed" + err.Error())
	}
}
