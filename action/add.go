package action

import (
	"context"

	"github.com/urfave/cli/v3"
)

func AddCommand() *cli.Command {
	return &cli.Command{
		Name:  "add",
		Usage: "Adds and installs a new package to the GSMC packfile",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			// dirpath, filename := cmd.String("mcdir"), cmd.String("packfile")
			// srcpath := filepath.Join(dirpath, filename)

			return nil
		},
	}
}
