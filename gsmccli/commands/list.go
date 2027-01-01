package commands

import (
	"context"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmccli/internal"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
)

func ListCommand() *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "Lists all tracked and untracked packages in the Minecraft directory",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			mcdir, srcpath := cmd.String("mcdir"), cmd.String("packfile")
			if !filepath.IsAbs(srcpath) {
				srcpath = filepath.Join(mcdir, srcpath)
			}

			instance := gsmclib.ReadInstance(mcdir)
			packfile, err := gsmclib.ReadPackfile(srcpath)
			if err != nil {
				return err
			}

			entries, index := internal.Entries(instance, packfile), 0

			for hash, entry := range entries {
				internal.XprintIndexed(hash, index, len(entries),
					func() { internal.XxprintEntry(hash, entry) },
				)

				index++
			}

			return nil
		},
	}
}
