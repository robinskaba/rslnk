package cmd

import (
	"fmt"
	"os/exec"

	"github.com/robinskaba/rslnk/internal/locate"
	"github.com/robinskaba/rslnk/internal/shortcuts"
	"github.com/robinskaba/rslnk/internal/ux"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "TODO",
	Long:  "TODO",
	Run:   runRunCmd,
}

func init() {
	runCmd.Flags().String("place", "", "TODO desc")
	runCmd.Flags().String("universe", "", "TODO desc")
	runCmd.Flags().String("self", "", "TODO desc") // path to the shortcut used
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
		ux.Misuse(out, "requires both place id and universe id or neither")
	}

	// update shortcut icon with latest versions
	self, _ := cmd.Flags().GetString("self")
	if self != "" {
		err = shortcuts.UpdateIconToExe(self, lastVersion)
		if err != nil {
			ux.Warning(out, "failed to update shortcut icon", err)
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
