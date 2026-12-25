package gsmccli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func InfoCommand() *cli.Command {
	return &cli.Command{
		Name:  "info",
		Usage: "Displays package metadata for an existing package file",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'info'")
			return nil
		},
	}
}
