package commands

import (
	"context"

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

			packfilename := cmd.String("packfile")
			packfilepath := gsmclib.JoinPackfilepath(mcdir, packfilename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			if err != nil {
				return err
			}

			entries := internal.ReadEntries(packfile, instance)

			internal.XprintUnindexed("Packfile", func() { internal.XxprintPackfile(packfilepath, packfile) })

			internal.XprintUnindexed("Instance", func() { internal.XxprintInstance(mcdir, instance) })

			internal.XprintUnindexed("Overview", func() { internal.XxprintOverview(packfile, instance, entries) })

			return nil
		},
	}
}
