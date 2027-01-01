package commands

import (
	"context"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmccli/output"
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
			args := cmd.StringArgs("files")

			mcdir, pfpath := cmd.String("mcdir"), cmd.String("packfile")
			if !filepath.IsAbs(pfpath) {
				pfpath = filepath.Join(mcdir, pfpath)
			}

			packfile, err := gsmclib.ReadPackfile(pfpath)
			if err != nil {
				return err
			}

			instance := gsmclib.ReadInstance(mcdir)

			for index, arg := range args {
				var pkgpath, pkghash string
				if dirs, ok := instance[arg]; ok {
					for _, pkgpaths := range dirs {
						pkgpath, pkghash = pkgpaths[0], arg
						break
					}
				} else if hash, err := gsmclib.HashPackage(arg); err == nil {
					pkgpath, pkghash = arg, hash
				} else {
					output.Index(arg, index, len(args), func() { output.Error("Bad argument.") })
					continue
				}

				metadata, err := reader.MetadataReader.Read(pkgpath)
				if err != nil {
					output.Index(arg, index, len(args), func() { output.Error("Bad metadata.") })
					continue
				}

				if pkg, tracked := packfile.Packages[pkghash]; tracked {
					output.Index(arg, index, len(args),
						func() { output.Metadata(pkghash, pkgpath, metadata, instance) },
						func() { output.Package(pkghash, pkg, packfile) },
					)
				} else {
					output.Index(arg, index, len(args),
						func() { output.Metadata(pkghash, pkgpath, metadata, instance) },
					)
				}
			}

			return nil
		},
	}
}
