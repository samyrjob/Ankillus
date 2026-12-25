package cmd

import (
	"fmt"
	"os"

	deploycmd "ankillus/cmd/deploy"
	initcmd "ankillus/cmd/init"

	"github.com/spf13/cobra"
)

var (
	uppercase bool
	lowercase bool
	titlecase bool
	wordcount bool
	charcount bool
)

var rootCmd = &cobra.Command{
	Use:   "ankillus [text]",
	Short: "A simple deployment CLI tool",
	Long: `ankillus is a CLI tool for deployment by selecting the desired language and stack framework configurations.

You can provide text as arguments or pipe it in via stdin.
Multiple formatting options can be applied simultaneously.`,
	Args: cobra.ArbitraryArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("Initializing project...")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(initcmd.InitCmd)
	rootCmd.AddCommand(deploycmd.DeployCmd)
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
