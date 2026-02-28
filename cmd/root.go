package cmd

import (
	"fmt"
	"os"

	"grocy-cli/client"

	"github.com/joho/godotenv"
	"github.com/spf13/cobra"
)

const version = "0.1.0"

var (
	grocyClient *client.Client
	jsonOutput  bool
)

var rootCmd = &cobra.Command{
	Use:   "grocy-cli",
	Short: "CLI tool for interacting with a Grocy server",
	Long: `grocy-cli is a command-line interface for managing a Grocy ERP instance.

It supports managing products, stock, locations, barcodes (including
OpenFoodFacts lookups), quantity units, and shopping locations.

Configuration is via environment variables or a .env file in the
current directory:
  GROCY_URL      Base URL of the Grocy API (e.g. http://192.168.1.107:9283/api)
  GROCY_API_KEY  API key for authentication`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		// Skip client init for commands that don't need it
		if cmd.Name() == "version" || cmd.Name() == "help" {
			return nil
		}

		// Try loading .env from current directory (ignore errors)
		_ = godotenv.Load()

		url := os.Getenv("GROCY_URL")
		key := os.Getenv("GROCY_API_KEY")

		if url == "" {
			return fmt.Errorf("GROCY_URL environment variable is required")
		}
		if key == "" {
			return fmt.Errorf("GROCY_API_KEY environment variable is required")
		}

		grocyClient = client.New(url, key)
		return nil
	},
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("grocy-cli v%s\n", version)
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().BoolVar(&jsonOutput, "json", false, "Output in JSON format")
	rootCmd.AddCommand(versionCmd)
}
