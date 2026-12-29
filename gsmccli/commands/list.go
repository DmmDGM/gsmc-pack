package commands

import (
	"context"

	"github.com/dmmdgm/gsmc-pack/gsmccli/internal"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/dmmdgm/gsmc-pack/utility"
	"github.com/urfave/cli/v3"
)

func ListCommand() *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "Lists all tracked and untracked packages in the Minecraft directory",
		Flags: []cli.Flag{
			&cli.BoolFlag{
				Name:    "found",
				Aliases: []string{"f"},
				Value:   false,
				Usage:   "found only",
			},
			&cli.BoolFlag{
				Name:    "tracked",
				Aliases: []string{"t"},
				Value:   false,
				Usage:   "tracked only",
			},
			&cli.BoolFlag{
				Name:    "untracked",
				Aliases: []string{"u"},
				Value:   false,
				Usage:   "untracked only",
			},
			&cli.BoolFlag{
				Name:    "installed",
				Aliases: []string{"i"},
				Value:   false,
				Usage:   "installed only",
			},
			&cli.BoolFlag{
				Name:    "not-installed",
				Aliases: []string{"x"},
				Value:   false,
				Usage:   "not installed only",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {
			mcdir := cmd.String("mcdir")
			instance := gsmclib.ReadInstance(mcdir)

			packfilename := cmd.String("packfile")
			packfilepath := utility.JoinFilepaths(mcdir, packfilename)
			packfile, err := gsmclib.ReadPackfile(packfilepath)
			if err != nil {
				return err
			}

			found := cmd.Bool("found")
			tracked, untracked := cmd.Bool("tracked"), cmd.Bool("untracked")
			installed, notinstalled := cmd.Bool("installed"), cmd.Bool("not-installed")

			entries := internal.ListEntries(packfile, instance)
			entries = utility.FilterFuncMap(entries, func(_ string, entry internal.Entry) bool {
				switch true {
				case
					found && !entry.Found,
					tracked && !untracked && !entry.Tracked,
					!tracked && untracked && entry.Tracked,
					installed && !notinstalled && !entry.Installed,
					!installed && notinstalled && entry.Installed:
					return false
				default:
					return true
				}
			})

			index, total := 0, len(entries)

			for hash, entry := range entries {
				internal.XprintBlock(hash, index, total,
					func() { internal.XxprintEntry(entry) },
				)

				index++
			}

			return nil
		},
	}
}
