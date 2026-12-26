package gsmccli

import (
	"log"
	"os"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/modrinth"
	"github.com/urfave/cli/v3"
)

var (
	Registries map[gsmclib.API]gsmclib.Registry = map[gsmclib.API]gsmclib.Registry{
		gsmclib.ModrinthAPI: modrinth.ModrinthRegistry{},
	}
)

func New() *cli.Command {
	dirpath, err := os.Getwd()
	if err != nil {
		log.Fatal(err)
	}

	return &cli.Command{
		Name:    "gsmc-pack",
		Usage:   ":3",
		Version: gsmclib.BuildVersion,
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "mcdir",
				Aliases: []string{"m"},
				Value:   dirpath,
				Usage:   "Minecraft directory",
			},
			&cli.StringFlag{
				Name:    "packfile",
				Aliases: []string{"p"},
				Value:   gsmclib.DefaultPackfileFilename,
				Usage:   "packfile filepath",
			},
		},
		Commands: []*cli.Command{
			InitCommand(),
			SyncCommand(),
			AddCommand(),
			UpdateCommand(),
			TestCommand(),
			RemoveCommand(),
			StatCommand(),
			ListCommand(),
			InfoCommand(),
			FileCommand(),
			SearchCommand(),
			TrackCommand(),
			TrackallCommand(),
			MigrateCommand(),
		},
		UseShortOptionHandling: true,
	}
}
