package cmd

import (
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

	"github.com/robinskaba/rslnk/internal/app"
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
	runCmd.Flags().String("user", "", "Roblox user id of the account to open Studio as")
	runCmd.Flags().String("self", "", "path to the shortcut used") // path to the shortcut used
	rootCmd.AddCommand(runCmd)
}

func runRunCmd(cmd *cobra.Command, args []string) {
	out := cmd.OutOrStdout()
	lastVersion, err := locate.GetLatestVersionExecutable()
	if err != nil {
		ux.Fatal(out, "failed to locate Roblox Studio", err)
	}

	// update shortcut icons with latest versions
	self, _ := cmd.Flags().GetString("self")
	if self == "" {
		ux.Warning(out, "shortcut path should be specified", fmt.Errorf("missing shortcut path"))
	}
	updateShortcutIcons(out, self, lastVersion)

	// fetch run flags
	placesFlag, _ := cmd.Flags().GetString("places")
	placeIds := splitPlaceIds(placesFlag)
	universeId, _ := cmd.Flags().GetString("universe")

	if (len(placeIds) > 0) != (universeId != "") {
		ux.Misuse(out, "specify both place id and universe id, or neither")
	}

	userId, _ := cmd.Flags().GetString("user")
	if userId != "" && !validUserId(userId) {
		ux.Misuse(out, "user id must be a number")
	}

	var runArgs [][]string
	for _, placeId := range placeIds {
		runArgs = append(runArgs, []string{"--task", "EditPlace", "--placeId", placeId, "--universeId", universeId})
	}
	if len(runArgs) == 0 {
		runArgs = [][]string{{}} // no places: open Roblox Studio itself
	}
	if userId != "" {
		// the same flag Studio's account switcher relaunches itself with; the account must already be signed in there
		for i := range runArgs {
			runArgs[i] = append(runArgs[i], "-userid", userId)
		}
	}

	// with several places, let the first instance finish logging in before starting the rest:
	// instances that start together all refresh the same single-use login token and one gets logged out
	before := locate.SnapshotStudioLogs()
	exited, err := runRobloxStudio(lastVersion, runArgs[0])
	if err != nil {
		ux.Warning(out, "failed to start Roblox Studio", err)
	} else if len(runArgs) > 1 {
		err = locate.WaitForStudioLogin(before, exited, loginWaitTimeout)
		if err != nil {
			ux.Warning(out, "opening remaining places without confirmed login", err)
		}
	}

	for _, placeArgs := range runArgs[1:] {
		time.Sleep(500 * time.Millisecond)
		if _, err = runRobloxStudio(lastVersion, placeArgs); err != nil {
			ux.Warning(out, "failed to start Roblox Studio", err)
		}
	}
}

// updateShortcutIcons points the icons of every known shortcut at studioExe once Roblox Studio updates,
// so all shortcuts stay current whichever one is launched. The launched shortcut is added to the list,
// which is how shortcuts made before the list existed join it
func updateShortcutIcons(out io.Writer, self, studioExe string) {
	background, err := app.GetBackgroundExe()
	if err != nil {
		ux.Warning(out, "failed to locate rslnk proxy", err)
		return
	}

	list, err := app.LoadShortcutList()
	if err != nil {
		ux.Warning(out, "failed to read shortcut list", err)
	}

	added := false
	if self != "" {
		if self, err = app.ShortcutPath(self); err != nil {
			ux.Warning(out, "failed to get shortcut path", err)
			self = ""
		} else {
			added = list.Add(self)
		}
	}

	upToDate := strings.EqualFold(list.IconExe, studioExe)
	if upToDate && !added {
		return
	}

	// when the icons are up to date only a newly listed shortcut needs updating: its icon may predate the list
	failed := false
	var kept []string
	for _, lnk := range list.Shortcuts {
		if upToDate && !strings.EqualFold(lnk, self) {
			kept = append(kept, lnk)
			continue
		}
		ours, err := shortcuts.UpdateIcon(lnk, background, studioExe)
		if err != nil {
			ux.Warning(out, fmt.Sprintf("failed to update icon of <%s>", lnk), err)
			failed = true
		}
		if ours {
			kept = append(kept, lnk) // drop shortcuts that were deleted or no longer launch rslnk
		}
	}
	list.Shortcuts = kept

	if !upToDate {
		if err = shortcuts.UpdatePinnedShortcutIcons(background, studioExe); err != nil {
			ux.Warning(out, "failed to update pinned icons", err)
			failed = true
		}
		if !failed { // otherwise try again on the next launch
			list.IconExe = studioExe
		}
	}

	if err = list.Save(); err != nil {
		ux.Warning(out, "failed to save shortcut list", err)
	}
}

// splitPlaceIds parses a comma-separated list of place ids, ignoring blanks and a trailing comma
func splitPlaceIds(placesFlag string) []string {
	var placeIds []string
	for _, placeId := range strings.Split(placesFlag, ",") {
		if placeId = strings.TrimSpace(placeId); placeId != "" {
			placeIds = append(placeIds, placeId)
		}
	}
	return placeIds
}

// validUserId reports whether userId is a non-empty string of digits
func validUserId(userId string) bool {
	if userId == "" {
		return false
	}
	for _, r := range userId {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// long enough for the user to log in by hand if the first instance asks them to
const loginWaitTimeout = 3 * time.Minute

// runRobloxStudio launches Roblox Studio and returns a channel that is closed when the process exits
func runRobloxStudio(lastVersion string, runArgs []string) (<-chan struct{}, error) {
	rsCmd := exec.Command(lastVersion, runArgs...)
	if err := rsCmd.Start(); err != nil {
		return nil, err
	}
	exited := make(chan struct{})
	go func() {
		rsCmd.Wait()
		close(exited)
	}()
	return exited, nil
}
