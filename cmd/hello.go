package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

// helloCmd represents the hello command
var helloCmd = &cobra.Command{
	Use:   "hello",
	Short: "Print a greeting message",
	Long:  `Prints a greeting message to the console.`,
	Run: func(cmd *cobra.Command, args []string) {
		name, _ := cmd.Flags().GetString("name")
		fmt.Printf("Hello, %s!\n", name)
	},
}

func init() {
	// Register this command with the root command
	AddCommand(helloCmd)
	
	// Add flags
	helloCmd.Flags().StringP("name", "n", "World", "Name to greet")
}
