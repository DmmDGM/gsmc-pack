package commands

import (
	"context"
	"path/filepath"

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
			args := cmd.StringArgs("files")

			mcdir, srcpath := cmd.String("mcdir"), cmd.String("packfile")
			if !filepath.IsAbs(srcpath) {
				srcpath = filepath.Join(mcdir, srcpath)
			}

			instance := gsmclib.ReadInstance(mcdir)
			packfile, err := gsmclib.ReadPackfile(srcpath)
			if err != nil {
				return err
			}

			for index, arg := range args {
				var pkgpath, pkghash string
				if dirs, ok := instance[arg]; ok {
					for dirpath, filenames := range dirs {
						if len(filenames) > 0 {
							pkgpath, pkghash = filepath.Join(filenames[0]), arg
							break
						}
					}

					if pkgpath == "" {
						internal.XprintIndexed(arg, index, len(args), func() { internal.XxprintError("Bad argument.") })
						continue
					}
				} else if hash, err := gsmclib.HashPackage(arg); err == nil {
					pkgpath, pkghash = arg, hash
				} else {
					internal.XprintIndexed(arg, index, len(args), func() { internal.XxprintError("Bad argument.") })
					continue
				}

				metadata, err := reader.MetadataReader.Read(pkgpath)
				if err != nil {
					internal.XprintIndexed(arg, index, len(args), func() { internal.XxprintError("Bad metadata.") })
					continue
				}

				if pkg, tracked := packfile.Packages[pkghash]; tracked {
					internal.XprintIndexed(arg, index, len(args),
						func() { internal.XxprintMetadata(pkghash, pkgpath, metadata, instance) },
						func() { internal.XxprintPackage(pkghash, pkg, packfile) },
					)
				} else {
					internal.XprintIndexed(arg, index, len(args),
						func() { internal.XxprintMetadata(pkghash, pkgpath, metadata, instance) },
					)
				}
			}

			return nil
		},
	}
}
