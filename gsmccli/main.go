package gsmccli

import (
	"log"
	"os"

	"github.com/dmmdgm/gsmc-pack/gsmccli/command"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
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
				Value:   "gsmc-pack.json",
				Usage:   "packfile filepath",
			},
		},
		Commands: []*cli.Command{
			command.InitCommand(),
			command.SyncCommand(),
			command.AddCommand(),
			command.UpdateCommand(),
			command.RemoveCommand(),
			command.StatCommand(),
			command.ListCommand(),
			command.InfoCommand(),
			command.FileCommand(),
			command.SearchCommand(),
			command.TrackCommand(),
			command.TrackallCommand(),
			command.MigrateCommand(),
		},
		UseShortOptionHandling: true,
	}
}
