package gsmccli

import (
	"context"
	"fmt"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
)

func ListCommand() *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "Lists all tracked and untracked packages in the Minecraft directory",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			dirpath := cmd.String("mcdir")

			gsmclib.ScanClientMods(dirpath)
			fmt.Println("ran 'list'")
			return nil
		},
	}
}
