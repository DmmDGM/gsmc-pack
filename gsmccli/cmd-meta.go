package gsmccli

import (
	"context"
	"fmt"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
)

func MetaCommand() *cli.Command {
	return &cli.Command{
		Name:  "meta",
		Usage: "Parses package metadata for an existing package file",
		Arguments: []cli.Argument{
			&cli.StringArgs{
				Name: "files",
				Min:  1,
				Max:  -1,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			fmt.Println("ran 'meta'")

			files := cmd.StringArgs("files")
			for _, file := range files {
				fmt.Println(gsmclib.ReadFabricModMetadata(file))
			}
			return nil
		},
	}
}
