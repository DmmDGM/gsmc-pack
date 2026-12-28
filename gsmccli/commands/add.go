package commands

import (
	"context"

	"github.com/urfave/cli/v3"
)

func AddCommand() *cli.Command {
	return &cli.Command{
		Name:  "add",
		Usage: "Adds and installs a new package to the GSMC packfile",
		Arguments: []cli.Argument{
			&cli.StringArgs{
				Name: "queries",
				Min:  1,
				Max:  -1,
			},
		},
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "dry",
				Aliases: []string{"d"},
				Value:   false,
				Usage:   "dry run",
			},
			&cli.BoolFlag{
				Name:    "file",
				Aliases: []string{"f"},
				Value:   false,
				Usage:   "file only",
			},
			&cli.IntFlag{
				Name:    "retries",
				Aliases: []string{"r"},
				Value:   5,
				Usage:   "ratelimit retries",
			},
			&cli.BoolFlag{
				Name:    "save",
				Aliases: []string{"s"},
				Value:   false,
				Usage:   "save only",
			},
			&cli.IntFlag{
				Name:    "tracks",
				Aliases: []string{"t"},
				Value:   3,
				Usage:   "parallel tracks",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return nil
		},
	}
}
