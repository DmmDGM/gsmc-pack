package commands

import (
	"context"

	"github.com/dmmdgm/gsmc-pack/gsmccli/internal"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
)

func ListCommand() *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "Lists all tracked and untracked packages in the Minecraft directory",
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

			if found {
				entries = entries.Found()
			}

			if tracked && !untracked {
				entries = entries.Tracked()
			}

			if !tracked && untracked {
				entries = entries.Untracked()
			}

			if installed && !notinstalled {
				entries = entries.Installed()
			}

			if !installed && notinstalled {
				entries = entries.NotInstalled()
			}

			index, total := 0, len(entries)

			for hash, entry := range entries {
				internal.XprintIndexed(hash, index, total,
					func() { internal.XxprintLongList(entry) },
				)

				index++
			}

			return nil
		},
	}
}
