package cmd

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"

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
	addCmd.Flags().String("places", "", "id(s) of the place(s) to open")
	addCmd.Flags().String("universe", "", "id of the universe of the place")
	addCmd.Flags().String("user", "", "Roblox user id of the account to open Studio as")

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

	placesFlag, _ := cmd.Flags().GetString("places")
	placeIds := splitPlaceIds(placesFlag)
	universeId, _ := cmd.Flags().GetString("universe")

	if (len(placeIds) > 0) != (universeId != "") {
		ux.Misuse(out, "specify both place id and universe id, or neither")
	}
	if len(placeIds) > 0 {
		places := strings.Join(placeIds, ",") + ","
		shortcutArgs = append(shortcutArgs, []string{"--places", places, "--universe", universeId}...)
	}

	userId, _ := cmd.Flags().GetString("user")
	if userId != "" {
		if !validUserId(userId) {
			ux.Misuse(out, "user id must be a number")
		}
		shortcutArgs = append(shortcutArgs, "--user", userId)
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

	// list the shortcut so its icon is kept up to date whichever shortcut gets launched
	if lnkPath, err := app.ShortcutPath(shortcutAbsPath); err != nil {
		ux.Warning(out, "failed to get shortcut path", err)
	} else {
		list, err := app.LoadShortcutList()
		if err != nil {
			ux.Warning(out, "failed to read shortcut list", err)
		}
		list.Add(lnkPath)
		if err = list.Save(); err != nil {
			ux.Warning(out, "failed to save shortcut list", err)
		}
	}

	var details []string
	if len(placeIds) > 0 {
		details = append(details, fmt.Sprintf("places: %s, universe: %s", strings.Join(placeIds, ", "), universeId))
	}
	if userId != "" {
		details = append(details, fmt.Sprintf("user: %s", userId))
	}
	var successAppndx string
	if len(details) > 0 {
		successAppndx = fmt.Sprintf(" (%s)", strings.Join(details, ", "))
	}
	fmt.Fprintf(out, "successfully created a shortcut to %s%s\n", shortcutName, successAppndx)
}
