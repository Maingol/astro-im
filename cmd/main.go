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
		Flags:                  RootFlags, //重点关注
		Action:                 appRun,    //重点关注
	}

	err := app.Run(os.Args)
	if err != nil {
		panic("Cross Service setup failed" + err.Error())
	}
}
