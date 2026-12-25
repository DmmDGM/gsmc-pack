package gsmccli

import (
	"context"

	"github.com/urfave/cli/v3"
)

func InitCommand() *cli.Command {
	return &cli.Command{
		Name:  "init",
		Usage: "Initializes the GSMC packfile",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "dry",
				Aliases: []string{"d"},
				Value:   false,
				Usage:   "dry run",
			},
			&cli.BoolFlag{
				Name:    "new",
				Aliases: []string{"n"},
				Value:   false,
				Usage:   "fresh start",
			},
			&cli.BoolFlag{
				Name:    "yes",
				Aliases: []string{"y"},
				Value:   false,
				Usage:   "skip prompts",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			return nil
		},
	}
}
