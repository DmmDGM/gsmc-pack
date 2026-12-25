package action

import (
	"context"
	"fmt"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmcp"
	"github.com/dmmdgm/gsmc-pack/modrinth"
	"github.com/urfave/cli/v3"
)

func AddCommand() *cli.Command {
	return &cli.Command{
		Name:  "add",
		Usage: "Adds and installs a new package to the GSMC packfile",
		Arguments: []cli.Argument{
			&cli.StringArgs{
				Name: "queries",
				Min:  1,
				Max:  -1,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			dirpath, filename := cmd.String("mcdir"), cmd.String("packfile")
			srcpath := filepath.Join(dirpath, filename)

			packfile, err := gsmcp.ReadPackfile(srcpath)
			if err != nil {
				return err
			}

			queries := cmd.StringArgs("queries")

			fmt.Println(queries)

			var reg gsmcp.Registry = modrinth.ModrinthRegistry{}
			a, e := reg.FetchPackagesFromSlugEnvironment(queries[0], packfile.Environment, 5)
			if e != nil {
				return err
			}

			fmt.Printf("%+v\n", a)

			return nil
		},
	}
}
