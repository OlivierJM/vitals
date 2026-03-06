package cmd

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var serversCmd = &cobra.Command{
	Use:   "servers",
	Short: "Manage servers",
}

var serversListCmd = &cobra.Command{
	Use:   "list",
	Short: "List configured servers",
	Run: func(cmd *cobra.Command, args []string) {
		if cfg == nil || len(cfg.Servers) == 0 {
			fmt.Println("No servers configured. Run 'vitals config init' to generate a sample config.")
			return
		}
		fmt.Printf("%-20s %-20s %-6s %-10s %s\n", "NAME", "HOST", "PORT", "AUTH", "TAGS")
		fmt.Printf("%-20s %-20s %-6s %-10s %s\n", "----", "----", "----", "----", "----")
		for _, s := range cfg.Servers {
			tags := strings.Join(s.Tags, ", ")
			fmt.Printf("%-20s %-20s %-6d %-10s %s\n", s.Name, s.Host, s.Port, s.AuthType, tags)
		}
	},
}

func init() {
	serversCmd.AddCommand(serversListCmd)
	rootCmd.AddCommand(serversCmd)
}
