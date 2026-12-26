package gsmccli

import (
	"context"

	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
)

func SearchCommand() *cli.Command {
	return &cli.Command{
		Name:  "search",
		Usage: "Finds a package in online registries from a search query",
		Flags: []cli.Flag{
			&cli.IntFlag{
				Name:    "retries",
				Aliases: []string{"r"},
				Value:   5,
				Usage:   "ratelimit retries",
			},
		},
		Arguments: []cli.Argument{
			&cli.StringArgs{
				Name: "queries",
				Min:  1,
				Max:  -1,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			mcdir, filename := cmd.String("mcdir"), cmd.String("packfile")
			packfilepath := JoinPackfileSrcpath(mcdir, filename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			if err != nil {
				return err
			}

			retries := cmd.Int("retries")

			queries := cmd.StringArgs("queries")
			total := len(queries)

		QueryLoop:
			for index, query := range queries {
				api, id, tag, environment := gsmclib.ParseQuery(query)
				registries := PickRegistries([]gsmclib.API{api})
				switch true {
				case tag != nil:
					for _, registry := range registries {
						hash, pkg, err := registry.FetchPackageFromIDTag(id, *tag, retries)
						if err == nil {
							PrintPackage(query, index, total, hash, pkg, packfile.Environment)
							continue QueryLoop
						}

						hash, pkg, err = registry.FetchPackageFromSlugTag(id, *tag, retries)
						if err == nil {
							PrintPackage(query, index, total, hash, pkg, packfile.Environment)
							continue QueryLoop
						}
					}
				case environment != nil:
					populated := environment.PopulateUnknowns(packfile.Environment)
					for _, registry := range registries {
						hashes, pkgs, err := registry.FetchPackagesFromIDEnvironment(id, populated, retries)
						if err == nil && len(hashes) > 0 {
							PrintPackage(query, index, total, hashes[0], pkgs[hashes[0]], packfile.Environment)
							continue QueryLoop
						}

						hashes, pkgs, err = registry.FetchPackagesFromSlugEnvironment(id, populated, retries)
						if err == nil && len(hashes) > 0 {
							PrintPackage(query, index, total, hashes[0], pkgs[hashes[0]], packfile.Environment)
							continue QueryLoop
						}
					}
				}

				PrintMissingPackage(query, index, total)
			}

			return nil
		},
	}
}
