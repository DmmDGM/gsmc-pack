package command

import (
	"context"
	"path/filepath"

	"github.com/dmmdgm/gsmc-pack/gsmccli/auxiliary"
	"github.com/dmmdgm/gsmc-pack/gsmccli/output"
	"github.com/dmmdgm/gsmc-pack/gsmclib"
	"github.com/urfave/cli/v3"
)

func ListCommand() *cli.Command {
	return &cli.Command{
		Name:  "list",
		Usage: "Lists all tracked and untracked packages in the Minecraft directory",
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

			index := 0
			for hash, entry := range entries {
				output.Index(hash, index, len(entries), func() { output.Entry(hash, entry) })
				index++
			}

			return nil
		},
	}
}
