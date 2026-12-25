package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/spf13/cobra"
)

var (
	version = "dev"

	flagServer  string
	flagToken   string
	flagProfile string
	flagJSON    bool
)

var rootCmd = &cobra.Command{
	Use:           "codedock",
	Short:         "Codedock CLI - Manage your self-hosted Codedock server",
	Long:          `A command line interface to authenticate and deploy applications to your Codedock self-hosted PaaS.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the codedock CLI version",
	RunE: func(cmd *cobra.Command, args []string) error {
		if flagJSON {
			return outputJSON(map[string]string{
				"version": version,
				"os":      runtime.GOOS,
				"arch":    runtime.GOARCH,
			})
		}
		fmt.Printf("codedock %s %s/%s\n", version, runtime.GOOS, runtime.GOARCH)
		return nil
	},
}

func init() {
	rootCmd.PersistentFlags().StringVar(&flagServer, "server", "", "Codedock server URL override")
	rootCmd.PersistentFlags().StringVar(&flagToken, "token", "", "Authentication token override")
	rootCmd.PersistentFlags().StringVar(&flagProfile, "profile", "", "Named config profile to use")
	rootCmd.PersistentFlags().BoolVar(&flagJSON, "json", false, "Output machine-readable JSON to stdout")
	rootCmd.AddCommand(versionCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
