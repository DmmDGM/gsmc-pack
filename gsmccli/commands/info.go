package commands

import (
	"context"
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmccli/internal"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata/reader"
	"github.com/urfave/cli/v3"
)

func InfoCommand() *cli.Command {
	return &cli.Command{
		Name:  "info",
		Usage: "Checks info for an existing package file",
		Arguments: []cli.Argument{
			&cli.StringArgs{
				Name: "files",
				Min:  1,
				Max:  -1,
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			mcdir := cmd.String("mcdir")
			instance := gsmclib.ReadInstance(mcdir)

			packfilename := cmd.String("packfile")
			packfilepath := gsmclib.JoinPackfilepath(mcdir, packfilename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			if err != nil {
				return err
			}

			files := cmd.StringArgs("files")
			total := len(files)

			for index, file := range files {
				hash, err := gsmclib.HashPackage(file)
				if err != nil {
					for _, directory := range instance {
						if entrypaths, ok := directory[file]; ok && len(entrypaths) > 0 {
							file, hash, err = entrypaths[0], file, nil
							break
						}
					}
				}
				if err != nil {
					internal.XprintIndexed(file, index, total,
						func() { internal.XxprintError("Bad file.") },
					)
					continue
				}

				metadata, err := reader.MetadataReader.Read(file)
				if err != nil {
					internal.XprintIndexed(file, index, total,
						func() { internal.XxprintError("Bad metadata.") },
					)
					continue
				}

				var locations []string
				pkg, tracked := packfile.Packages[hash]
				installed := false
				for pkgtype, directory := range instance {
					if paths, ok := directory[hash]; ok {
						locations = slices.Concat(locations, paths)

						if !installed && tracked {
							installed = pkgtype.Which(pkg.Types) != gsmclib.UnknownType
						}
					}
				}

				if tracked {
					internal.XprintIndexed(file, index, total,
						func() { internal.XxprintMetadata(hash, tracked, installed, metadata, file, locations) },
						func() { internal.XxprintPackage(hash, pkg, packfile) },
					)
				} else {
					internal.XprintIndexed(file, index, total,
						func() { internal.XxprintMetadata(hash, tracked, installed, metadata, file, locations) },
					)
				}
			}

			return nil
		},
	}
}
