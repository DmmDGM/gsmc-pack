package commands

import (
	"context"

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
			// mcdir, packfilename := cmd.String("mcdir"), cmd.String("packfile")
			// instance := gsmclib.ReadInstance(mcdir)
			// packfilepath := gsmclib.JoinPackfilepath(mcdir, packfilename)
			// packfile, err := gsmclib.ReadPackfile(packfilepath)
			// if err != nil {
			// 	return err
			// }

			// files := cmd.StringArgs("files")
			// total := len(files)

			// for index, file := range files {
			// 	hash, err := gsmclib.HashFileSHA1(file)
			// 	if err != nil {
			// 		PrintInvalidMetadata(file, index, total)
			// 	}

			// 	metadata, err := gsmclib.ReadMetadata(file)
			// 	if err != nil {
			// 		PrintInvalidMetadata(file, index, total)
			// 	}

			// 	locations := instance.FileLocations(hash)

			// 	if pkg, ok := packfile.Packages[hash]; ok {
			// 		installations := instance.PackageInstallations(hash, pkg)

			// 		PrintValidMetadata(index, total, hash, metadata, locations, installations)
			// 	} else {
			// 		installations := []string{}

			// 		PrintValidMetadata(index, total, hash, metadata, locations, installations)
			// 	}
			// }

			return nil
		},
	}
}
