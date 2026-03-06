package cmd

import (
	"fmt"
	"os"

	"github.com/olivierjm/vitals/config"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage configuration",
}

var configInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Generate a sample configuration file",
	RunE: func(cmd *cobra.Command, args []string) error {
		path := config.DefaultPath()

		if _, err := os.Stat(path); err == nil {
			return fmt.Errorf("config file already exists at %s", path)
		}

		if err := os.WriteFile(path, []byte(config.SampleConfig()), 0600); err != nil {
			return fmt.Errorf("failed to write config file: %w", err)
		}

		fmt.Printf("Sample config written to %s\n", path)
		fmt.Println("Edit it with your server details and run 'vitals collect' to get started.")
		return nil
	},
}

func init() {
	configCmd.AddCommand(configInitCmd)
	rootCmd.AddCommand(configCmd)
}
