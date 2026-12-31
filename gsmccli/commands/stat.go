package commands

import (
	"context"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmccli/internal"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
)

func StatCommand() *cli.Command {
	return &cli.Command{
		Name:  "stat",
		Usage: "Gives overview for all tracked and untracked packages in the Minecraft directory",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			mcdir := cmd.String("mcdir")
			instance := gsmclib.ReadInstance(mcdir)

			srcpath := cmd.String("packfile")
			if !filepath.IsAbs(srcpath) {
				srcpath = filepath.Join(mcdir, srcpath)
			}
			packfile, err := gsmclib.ReadPackfile(srcpath)
			if err != nil {
				return err
			}

			entries := internal.Entries(packfile, instance)

			internal.XprintUnindexed(srcpath,
				func() { internal.XxprintStat(mcdir, srcpath, packfile, instance, entries) },
			)

			return nil
		},
	}
}
