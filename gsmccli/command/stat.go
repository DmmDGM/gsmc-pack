package command

import (
	"context"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmccli/auxiliary"
	"github.com/dmmdgm/gsmc-pack/gsmccli/output"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
)

func StatCommand() *cli.Command {
	return &cli.Command{
		Name:  "stat",
		Usage: "Gives overview for all tracked and untracked packages in the Minecraft directory",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			mcdir, pfpath := cmd.String("mcdir"), cmd.String("packfile")
			if !filepath.IsAbs(pfpath) {
				pfpath = filepath.Join(mcdir, pfpath)
			}

			packfile, err := gsmclib.ReadPackfile(pfpath)
			if err != nil {
				return err
			}

			instance := gsmclib.ReadInstance(mcdir)
			entries := auxiliary.Entries(instance, packfile)

			output.Block(pfpath, func() { output.Overview(mcdir, pfpath, instance, packfile, entries) })

			return nil
		},
	}
}
