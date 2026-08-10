package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// version is overridden at build time via:
//
//	go build -ldflags "-X github.com/dyl0115/listnr/cmd.version=x.y.z"
var version = "dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the listnr version",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Fprintln(cmd.OutOrStdout(), "listnr "+version)
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
