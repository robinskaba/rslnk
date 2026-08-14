package cmd

import (
	"fmt"

	"github.com/robinskaba/rslnk/internal/app"
	"github.com/robinskaba/rslnk/internal/ux"
	"github.com/spf13/cobra"
)

var setupCmd = &cobra.Command{
	Use:   "setup",
	Short: "install and configure rslnk",
	Long:  "install the rslnk executable to a permanent location and add it to PATH",
	Run:   runSetup,
}

func init() {
	rootCmd.AddCommand(setupCmd)
}

func runSetup(cmd *cobra.Command, args []string) {
	out := cmd.OutOrStdout()
	fmt.Fprintln(out, "installing rslnk...")
	location, err := app.Setup()
	if err != nil {
		ux.Fatal(out, "failed to install rslnk", err)
	}
	fmt.Fprintf(out, "installed rslnk to <%s> and added it to PATH; please reopen your terminal to continue\n", location)
}
