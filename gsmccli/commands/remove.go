package commands

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func RemoveCommand() *cli.Command {
	return &cli.Command{
		Name:  "remove",
		Usage: "Removes and uninstalls a tracked package from the GSMC packfile",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'remove'")
			return nil
		},
	}
}
