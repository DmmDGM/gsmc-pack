package commands

import (
	"context"
	"slices"

	"github.com/dmmdgm/gsmc-pack/gsmccli/internal"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/metadata"
	"github.com/dmmdgm/gsmc-pack/utility"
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
			packfilepath := utility.JoinFilepaths(mcdir, packfilename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			if err != nil {
				return err
			}

			files := cmd.StringArgs("files")
			total := len(files)

			for index, file := range files {
				hash, err := utility.HashFileSHA1(file)
				if err != nil {
					internal.XprintBlock(file, index, total,
						func() { internal.XxprintError("Bad file.") },
					)
					continue
				}

				metadata, err := metadata.ReadMetadata(file)
				if err != nil {
					internal.XprintBlock(file, index, total,
						func() { internal.XxprintError("Bad metadata.") },
					)
					continue
				}

				var locations []string
				for _, directory := range instance {
					if files, ok := directory[hash]; ok {
						locations = slices.Concat(locations, files)
					}
				}

				if pkg, ok := packfile.Packages[hash]; ok {
					internal.XprintBlock(file, index, total,
						func() { internal.XxprintMetadata(hash, metadata, true, locations) },
						func() { internal.XxprintPackage(hash, pkg, packfile.Environment) },
					)
				} else {
					internal.XprintBlock(file, index, total,
						func() { internal.XxprintMetadata(hash, metadata, false, locations) },
					)
				}
			}

			return nil
		},
	}
}
