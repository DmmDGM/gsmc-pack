package commands

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"
)

func TestCommand() *cli.Command {
	return &cli.Command{
		Name:  "test",
		Usage: "Checks environment compatibility for a tracked package in the GSMC packfile",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'test'")
			return nil
		},
	}
}
