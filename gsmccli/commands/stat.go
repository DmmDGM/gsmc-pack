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
			mcdir, srcpath := cmd.String("mcdir"), cmd.String("packfile")
			if !filepath.IsAbs(srcpath) {
				srcpath = filepath.Join(mcdir, srcpath)
			}

			instance := gsmclib.ReadInstance(mcdir)
			packfile, err := gsmclib.ReadPackfile(srcpath)
			if err != nil {
				return err
			}

			entries := internal.Entries(instance, packfile)

			internal.XprintUnindexed(srcpath, func() { internal.XxprintEntries(mcdir, srcpath, instance, packfile, entries) })

			return nil
		},
	}
}
