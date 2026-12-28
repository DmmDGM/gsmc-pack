package commands

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func StatCommand() *cli.Command {
	return &cli.Command{
		Name:  "stat",
		Usage: "Summarizes details for all tracked and untracked packages in the Minecraft directory",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'stat'")
			return nil
		},
	}
}
