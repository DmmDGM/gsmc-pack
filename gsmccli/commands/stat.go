package commands

import (
	"context"

	"github.com/dmmdgm/gsmc-pack/gsmccli/internal"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility"
	"github.com/urfave/cli/v3"
)

func StatCommand() *cli.Command {
	return &cli.Command{
		Name:  "stat",
		Usage: "Gives overview for all tracked and untracked packages in the Minecraft directory",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			mcdir := cmd.String("mcdir")
			instance := gsmclib.ReadInstance(mcdir)

			packfilename := cmd.String("packfile")
			packfilepath := utility.JoinFilepaths(mcdir, packfilename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			if err != nil {
				return err
			}

			internal.XprintStat(mcdir, packfilepath, packfile, instance)

			return nil
		},
	}
}
