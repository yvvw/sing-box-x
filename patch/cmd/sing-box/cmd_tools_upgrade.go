//go:build with_tools_upgrade

package main

import (
	"context"
	"fmt"
	"os"

	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/experimental/upgrade"
	"github.com/spf13/cobra"
)

var upgradeOptions upgrade.Options

var commandToolsUpgrade = &cobra.Command{
	Use:                   "upgrade [flags] [version]",
	Args:                  cobra.MaximumNArgs(1),
	Short:                 "Install Latest or a specified version (allows downgrade)",
	DisableFlagsInUseLine: true,
	Run:                   runToolsUpgrade,
}

func init() {
	flags := commandToolsUpgrade.Flags()
	flags.BoolVarP(&upgradeOptions.Force, "force", "f", false, "skip version checks")
	flags.StringVarP(&upgradeOptions.Repo, "repo", "R", upgrade.DefaultRepo, "GitHub release repository")
	flags.StringVar(&upgradeOptions.Token, "github-token", "", "GitHub token (env: GITHUB_TOKEN)")

	commandTools.AddCommand(commandToolsUpgrade)
}

func runToolsUpgrade(_ *cobra.Command, args []string) {
	opts := upgradeOptions
	if len(args) == 1 {
		opts.Version = args[0]
	}
	if opts.CurrentVersion == "" {
		opts.CurrentVersion = C.Version
	}
	if err := upgrade.Run(context.Background(), opts); err != nil {
		fmt.Fprintf(os.Stderr, "upgrade: %v\n", err)
		os.Exit(1)
	}
}
