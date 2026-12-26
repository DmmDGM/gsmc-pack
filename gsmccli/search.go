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
			retries := cmd.Int("retries")

			queries := cmd.StringArgs("queries")
			total := len(queries)

			dirpath, filename := cmd.String("mcdir"), cmd.String("packfile")
			srcpath := JoinPackfileSrcpath(dirpath, filename)
			packfile, err := gsmclib.ReadPackfile(srcpath)
			if err != nil {
				return err
			}

		QueryLoop:
			for index, query := range queries {
				api, id, tag, environment := gsmclib.ParseQuery(query)

				var registries map[gsmclib.API]gsmclib.Registry
				if api == gsmclib.AnyAPI {
					registries = Registries
				} else if registry, ok := registries[api]; ok {
					registries = map[gsmclib.API]gsmclib.Registry{api: registry}
				}

				if tag != nil {
					for _, registry := range registries {
						hash, pkg, err := registry.FetchPackageFromIDTag(id, *tag, retries)
						if err == nil {
							PrintTitledPackage(query, index, total, hash, pkg, packfile.Environment)
							continue QueryLoop
						}

						hash, pkg, err = registry.FetchPackageFromSlugTag(id, *tag, retries)
						if err == nil {
							PrintTitledPackage(query, index, total, hash, pkg, packfile.Environment)
							continue QueryLoop
						}
					}
				} else if environment != nil {
					populated := environment.PopulateUnknowns(packfile.Environment)
					for _, registry := range registries {
						hashes, pkgs, err := registry.FetchPackagesFromIDEnvironment(id, populated, retries)
						if err == nil && len(hashes) > 0 {
							hash, pkg := hashes[0], pkgs[hashes[0]]
							PrintTitledPackage(query, index, total, hash, pkg, packfile.Environment)
							continue QueryLoop
						}

						hashes, pkgs, err = registry.FetchPackagesFromSlugEnvironment(id, populated, retries)
						if err == nil && len(hashes) > 0 {
							hash, pkg := hashes[0], pkgs[hashes[0]]
							PrintTitledPackage(query, index, total, hash, pkg, packfile.Environment)
							continue QueryLoop
						}
					}
				}

				PrintTitledMissingPackage(query, index, total)
			}

			return nil
		},
	}
}
