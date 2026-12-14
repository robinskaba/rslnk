package cmd

import (
	"context"
	"errors"
	"fmt"

	"github.com/robinskaba/rslnk/internal/app"
	"github.com/robinskaba/rslnk/internal/ux"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "update rslnk to the latest version",
	Long:  "download the latest release of rslnk and install it in place of the current version",
	Run:   runUpdate,
}

func init() {
	rootCmd.AddCommand(updateCmd)
}

func runUpdate(cmd *cobra.Command, args []string) {
	out := cmd.OutOrStdout()

	fmt.Fprintln(out, "checking for the latest version...")
	updated, latest, err := app.Update(context.Background(), Version)
	if err != nil {
		if errors.Is(err, app.ErrNotSetup) {
			ux.Misuse(out, "rslnk is not set up yet, run './rslnk.exe setup' on the downloaded executable")
		}
		ux.Fatal(out, "failed to update rslnk", err)
	}

	if !updated {
		fmt.Fprintf(out, "rslnk is already at the latest version (%s)\n", latest)
	} else {
		fmt.Fprintf(out, "rslnk was updated to %s\n", latest)
	}
}
