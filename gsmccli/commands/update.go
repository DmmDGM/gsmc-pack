package commands

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func UpdateCommand() *cli.Command {
	return &cli.Command{
		Name:  "update",
		Usage: "Updates and reinstalls a tracked package in the GSMC packfile",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'update'")
			return nil
		},
	}
}
