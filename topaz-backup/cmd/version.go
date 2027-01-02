package cmd

import (
	"context"

	"github.com/aserto-dev/topaz/topaz-backup/version"
	"github.com/aserto-dev/topaz/topaz/cc"
)

func (cmd *VersionCmd) Run(ctx context.Context) error {
	vi := version.GetVersionInfo()
	if cmd.NoArt {
		vi.AsciiArt = ""
	}

	if cmd.Json {
		str, err := vi.JSONString()
		if err != nil {
			return err
		}

		cc.Con().Info().Msg("%s\n", str)

		return nil
	}

	cc.Con().Info().Msg("%s\n", vi.String())

	return nil
}
