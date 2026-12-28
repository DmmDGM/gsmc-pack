package commands

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func SyncCommand() *cli.Command {
	return &cli.Command{
		Name:  "sync",
		Usage: "Installs all tracked packages in the GSMC packfile",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'sync'")
			return nil
		},
	}
}
