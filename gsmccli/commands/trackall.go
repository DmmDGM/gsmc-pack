package commands

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func TrackallCommand() *cli.Command {
	return &cli.Command{
		Name:  "trackall",
		Usage: "Adds all untracked packages in the Minecraft directory to the GSMC packfile",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'trackall'")
			return nil
		},
	}
}
