package commands

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func TrackCommand() *cli.Command {
	return &cli.Command{
		Name:  "track",
		Usage: "Adds an untracked package in the Minecraft directory to the GSMC packfile",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'track'")
			return nil
		},
	}
}
