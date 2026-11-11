package cmd

import (
	"fmt"
	"os/exec"
	"strings"
	"time"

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
	runCmd.Flags().String("places", "", "id of the place to open")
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

	// fetch run flags
	placesFlag, _ := cmd.Flags().GetString("places")
	placeIds := strings.Split(placesFlag, ",")
	if placeIds[len(placeIds)-1] == "" {
		placeIds = placeIds[:len(placeIds)-1]
	}

	universeId, _ := cmd.Flags().GetString("universe")
	var runArgs [][]string
	if (len(placeIds) >= 1 && placeIds[0] != "") || universeId != "" {
		for _, placeId := range placeIds {
			runArgs = append(runArgs, []string{"--task", "EditPlace", "--placeId", placeId, "--universeId", universeId})
		}
	} else if !((len(placeIds) == 0 || (len(placeIds) == 1 && placeIds[0] == "")) && universeId == "") {
		ux.Misuse(out, "specify both place id and universe id, or neither")
	}

	for p, placeArgs := range runArgs {
		err = runRobloxStudio(lastVersion, placeArgs)
		if err != nil {
			ux.Warning(out, "failed to start Roblox Studio", err)
		}
		if p < len(runArgs)-1 {
			time.Sleep(500 * time.Millisecond)
		}
	}
}

func runRobloxStudio(lastVersion string, runArgs []string) error {
	// launch roblox studio
	rsCmd := exec.Command(lastVersion, runArgs...)
	return rsCmd.Start()
}
