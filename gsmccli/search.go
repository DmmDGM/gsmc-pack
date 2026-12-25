package gsmccli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func SearchCommand() *cli.Command {
	return &cli.Command{
		Name:  "search",
		Usage: "Finds a package in online registries from a search query",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'search'")
			return nil
		},
	}
}
