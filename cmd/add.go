package cmd

import (
	"errors"
	"fmt"
	"path/filepath"

	"github.com/robinskaba/rslnk/internal/app"
	"github.com/robinskaba/rslnk/internal/locate"
	"github.com/robinskaba/rslnk/internal/shortcuts"
	"github.com/robinskaba/rslnk/internal/ux"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add",
	Short: "add a shortcut to a place",
	Long:  "create a new shortcut to open Roblox Studio to a specific place",
	Args:  cobra.ExactArgs(1), // shortcut destination / name
	Run:   runAdd,
}

func init() {
	addCmd.PersistentFlags().Bool("apps", false, "add the shortcut to Windows Search Menu")

	addCmd.Flags().String("place", "", "id of the place to open")
	addCmd.Flags().String("universe", "", "id of the universe of the place")

	rootCmd.AddCommand(addCmd)
}

func runAdd(cmd *cobra.Command, args []string) {
	out := cmd.OutOrStdout()

	shortcutName := args[0] // name or an absolute path
	shortcutAbsPath, err := filepath.Abs(shortcutName)
	if err != nil {
		ux.Fatal(out, "failed to get shortcut path", err)
	}

	shortcutArgs := []string{"run", "--self", fmt.Sprintf("\"%s\"", shortcutAbsPath)} // 'run' required to run the cmd command
	placeId, _ := cmd.Flags().GetString("place")
	universeId, _ := cmd.Flags().GetString("universe")
	if placeId != "" || universeId != "" {
		shortcutArgs = append(shortcutArgs, []string{"--place", placeId, "--universe", universeId}...)
	} else if !(placeId == "" && universeId == "") {
		ux.Misuse(out, "specify both place id and universe id, or neither")
	}

	self, err := app.GetBackgroundExe()
	if err != nil {
		if errors.Is(err, app.ErrNotSetup) {
			ux.Misuse(out, "rslnk is not set up yet, run './rslnk.exe setup' on the downloaded executable")
		} else {
			ux.Fatal(out, "failed to locate rslnk proxy", err)
		}
	}
	studio, err := locate.GetLatestVersionExecutable()
	if err != nil {
		ux.Fatal(out, "failed to find Roblox Studio", err)
	}

	err = shortcuts.Create(shortcutName, self, studio, shortcutArgs)
	if err != nil {
		ux.Fatal(out, fmt.Sprintf("failed to create a shortcut in <%s>", shortcutName), err)
	}

	pinToApps, _ := cmd.Flags().GetBool("apps")
	if pinToApps {
		err = shortcuts.AddToApps(shortcutName)
		if err != nil {
			ux.Fatal(out, "failed to pin to app search", err)
		}
	}

	var successAppndx string
	if placeId != "" || universeId != "" {
		successAppndx = fmt.Sprintf(" (place: %s, universe: %s)", placeId, universeId)
	}
	fmt.Fprintf(out, "successfully created a shortcut to %s%s\n", shortcutName, successAppndx)
}
