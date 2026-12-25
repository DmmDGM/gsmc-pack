package gsmccli

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func CacheCommand() *cli.Command {
	return &cli.Command{
		Name:  "cache",
		Usage: "Modifies the caching behavior of GSMC Pack",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'cache'")
			return nil
		},
	}
}
