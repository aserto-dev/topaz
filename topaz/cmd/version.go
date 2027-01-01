package cmd

import (
	"context"
	"fmt"
	"os"

	"github.com/aserto-dev/topaz/topaz/cc"
	"github.com/aserto-dev/topaz/topaz/dockerx"
	"github.com/aserto-dev/topaz/topaz/version"
)

type VersionCmd struct {
	Container         bool   `short:"c" help:"display topazd container version" default:"false"`
	ContainerRegistry string `optional:"" default:"${container_registry}" env:"CONTAINER_REGISTRY" help:"container registry (host[:port]/repo)"`
	ContainerImage    string `optional:"" default:"${container_image}" env:"CONTAINER_IMAGE" help:"container image name"`
	ContainerTag      string `optional:"" default:"${container_tag}" env:"CONTAINER_TAG" help:"container tag"`
	ContainerPlatform string `optional:"" default:"${container_platform}" env:"CONTAINER_PLATFORM" help:"container platform"`
	ContainerVersion  string `optional:"" hidden:"" default:"" env:"CONTAINER_VERSION"`
	Json              bool   `flag:"json" help:"output version info as JSON object"`
	NoArt             bool   `flag:"no-art" help:"suppress ASCII art output"`
}

func (cmd *VersionCmd) Run(ctx context.Context) error {
	cmd.ContainerTag = cc.ContainerVersionTag(cmd.ContainerVersion, cmd.ContainerTag)

	if err := cmd.verInfo(); err != nil {
		return err
	}

	if !cmd.Container {
		return nil
	}

	dc, err := dockerx.New()
	if err != nil {
		return err
	}

	image := cc.Container(
		cmd.ContainerRegistry, // registry
		cmd.ContainerImage,    // image
		cmd.ContainerTag,      // tag
	)

	if !dc.ImageExists(image) {
		cc.Con().Warn().Msg("!!! container image %q does not exist locally", image)
		cc.Con().Msg("!!! run 'topaz update' to download")

		return nil
	}

	if err := dc.Run(
		dockerx.WithContainerImage(image),
		dockerx.WithEntrypoint([]string{"/app/topazd", "version"}),
		dockerx.WithContainerPlatform(cmd.ContainerPlatform),
		dockerx.WithContainerName("topazd-version"),
		dockerx.WithOutput(os.Stdout),
		dockerx.WithError(os.Stderr),
	); err != nil {
		return err
	}

	fmt.Fprintln(os.Stdout)

	return nil
}

func (cmd *VersionCmd) verInfo() error {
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
