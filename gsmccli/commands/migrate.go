package commands

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func MigrateCommand() *cli.Command {
	return &cli.Command{
		Name:  "migrate",
		Usage: "Migrates and reinstalls all tracked packages in the GSMC packfile to a new environment",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'migrate'")
			return nil
		},
	}
}
