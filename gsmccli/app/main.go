package app

import (
	"log"
	"os"

	"github.com/dmmdgm/gsmc-pack/gsmccli/commands"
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
				Value:   gsmclib.DefaultPackfileFilename,
				Usage:   "packfile filepath",
			},
		},
		Commands: []*cli.Command{
			commands.InitCommand(),
			commands.SyncCommand(),
			commands.AddCommand(),
			commands.UpdateCommand(),
			commands.TestCommand(),
			commands.RemoveCommand(),
			commands.StatCommand(),
			commands.ListCommand(),
			commands.MetaCommand(),
			commands.FileCommand(),
			commands.SearchCommand(),
			commands.TrackCommand(),
			commands.TrackallCommand(),
			commands.MigrateCommand(),
		},
		UseShortOptionHandling: true,
	}
}
