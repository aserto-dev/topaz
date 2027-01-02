package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/aserto-dev/topaz/topaz-opa/internal/plugin"
	"github.com/aserto-dev/topaz/topaz-opa/version"
	"github.com/open-policy-agent/opa/cmd"
	"github.com/spf13/cobra"
)

const brand string = "topaz-opa"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	// initialize builtins & plugins
	plugin.Init()

	rootCommand := &cobra.Command{
		Use:   brand,
		Short: "OPA with Topaz Directory support",
		Long:  "Extended Open Policy Agent (OPA) with Topaz support.",
	}

	rootCmd := cmd.Command(rootCommand, brand)

	versionCmd, _, err := rootCmd.Find([]string{"version"})
	if err == nil || versionCmd != nil {
		rootCmd.Root().RemoveCommand(versionCmd)

		rootCmd.AddCommand(newVersionCmd())
	}

	if err := rootCmd.ExecuteContext(ctx); err != nil {
		stop()
		os.Exit(1)
	}
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: `Print the version of ` + brand,
		Long:  `Show version and build information for ` + brand + `.`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.SilenceErrors = true
			cmd.SilenceUsage = true

			fmt.Fprint(cmd.OutOrStdout(), version.GetVersionInfo().String())

			return nil
		},
	}
}
