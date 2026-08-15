package cmd

import (
	"fmt"
	"os/exec"
	"strings"

	"github.com/robinskaba/rslnk/internal/locate"
	"github.com/robinskaba/rslnk/internal/shortcuts"
	"github.com/robinskaba/rslnk/internal/ux"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "run Roblox Studio via shortcut",
	Long:  "launch Roblox Studio using a generated shortcut, applying any configured arguments",
	Run:   runRunCmd,
}

func init() {
	runCmd.Flags().String("place", "", "id of the place to open")
	runCmd.Flags().String("universe", "", "id of the universe to open")
	runCmd.Flags().String("self", "", "path to the shortcut used") // path to the shortcut used
	rootCmd.AddCommand(runCmd)
}

func runRunCmd(cmd *cobra.Command, args []string) {
	out := cmd.OutOrStdout()
	lastVersion, err := locate.GetLatestVersionExecutable()
	if err != nil {
		ux.Fatal(out, "failed to locate Roblox Studio", err)
	}

	placeId, _ := cmd.Flags().GetString("place")
	universeId, _ := cmd.Flags().GetString("universe")
	var runArgs []string
	if placeId != "" || universeId != "" {
		runArgs = []string{"--task", "EditPlace", "--placeId", placeId, "--universeId", universeId}
	} else if !(placeId == "" && universeId == "") {
		ux.Misuse(out, "specify both place id and universe id, or neither")
	}

	// update shortcut icon with latest versions
	self, _ := cmd.Flags().GetString("self")
	if self != "" {
		if !strings.HasSuffix(self, ".lnk") {
			self += ".lnk"
		}
		err = shortcuts.UpdateIconToExe(self, lastVersion)
		if err != nil {
			ux.Warning(out, "failed to update shortcut icon", err)
		}
		err = shortcuts.UpdatePinnedShortcutIcons(self, lastVersion)
		if err != nil {
			ux.Warning(out, "failed to update pinned icons", err)
		}
	} else {
		ux.Warning(out, "shortcut path should be specified", fmt.Errorf("missing shortcut path"))
	}

	// launch roblox studio
	rsCmd := exec.Command(lastVersion, runArgs...)
	err = rsCmd.Start()
	if err != nil {
		ux.Fatal(out, "failed to start Roblox Studio", err)
	}
}
