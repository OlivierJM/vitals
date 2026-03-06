package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var skillsCmd = &cobra.Command{
	Use:   "skills",
	Short: "Manage skills",
}

var skillsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List available skills",
	Run: func(cmd *cobra.Command, args []string) {
		allSkills := skills.List()
		if len(allSkills) == 0 {
			fmt.Println("No skills available.")
			return
		}
		fmt.Printf("%-20s %s\n", "NAME", "DESCRIPTION")
		fmt.Printf("%-20s %s\n", "----", "-----------")
		for _, s := range allSkills {
			fmt.Printf("%-20s %s\n", s.Name(), s.Description())
		}
	},
}

func init() {
	skillsCmd.AddCommand(skillsListCmd)
	rootCmd.AddCommand(skillsCmd)
}
