package gsmccli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func FileCommand() *cli.Command {
	return &cli.Command{
		Name:  "file",
		Usage: "Finds a package in online registries from an existing package file",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'file'")
			return nil
		},
	}
}
