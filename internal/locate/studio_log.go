package locate

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// log lines Roblox Studio writes once the user session is authenticated
var loginSuccessMarkers = [][]byte{
	[]byte("login [end][success]"),
	[]byte("Authenticated : YES"),
}

var ErrLoginWaitTimeout = errors.New("timed out waiting for Roblox Studio to log in")
var ErrStudioExited = errors.New("Roblox Studio exited before logging in")

func studioLogsDir() (string, error) {
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cacheDir, "Roblox", "logs"), nil
}

func isStudioLog(name string) bool {
	return strings.Contains(name, "_Studio_") && strings.HasSuffix(name, ".log")
}

// SnapshotStudioLogs returns the names of Studio log files that exist right now,
// so logs created by a Studio launched afterwards can be told apart.
func SnapshotStudioLogs() map[string]struct{} {
	seen := map[string]struct{}{}
	dir, err := studioLogsDir()
	if err != nil {
		return seen
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return seen
	}
	for _, e := range entries {
		if !e.IsDir() && isStudioLog(e.Name()) {
			seen[e.Name()] = struct{}{}
		}
	}
	return seen
}

// WaitForStudioLogin blocks until a Studio log file that is not in before reports
// a successful login, exited is closed, or timeout passes.
//
// Waiting matters when opening several places: every Studio instance that starts
// with an expired access token refreshes it with the same single-use refresh token,
// and whichever instance loses that race ends up logged out.
func WaitForStudioLogin(before map[string]struct{}, exited <-chan struct{}, timeout time.Duration) error {
	dir, err := studioLogsDir()
	if err != nil {
		return err
	}

	deadline := time.After(timeout)
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()

	type tail struct {
		offset  int64
		partial []byte
	}
	tails := map[string]*tail{}

	for {
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !isStudioLog(name) {
				continue
			}
			if _, old := before[name]; old {
				continue
			}
			t, ok := tails[name]
			if !ok {
				t = &tail{}
				tails[name] = t
			}
			if found, err := scanNew(filepath.Join(dir, name), &t.offset, &t.partial); err == nil && found {
				return nil
			}
		}

		select {
		case <-exited:
			return ErrStudioExited
		case <-deadline:
			return ErrLoginWaitTimeout
		case <-ticker.C:
		}
	}
}

// scanNew reads what was appended to path since offset and reports whether it
// contains a login success marker. Only complete lines are matched; the unfinished
// last line is kept in partial for the next call.
func scanNew(path string, offset *int64, partial *[]byte) (bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()

	if _, err := f.Seek(*offset, io.SeekStart); err != nil {
		return false, err
	}
	chunk, err := io.ReadAll(f)
	if err != nil {
		return false, err
	}
	*offset += int64(len(chunk))

	data := append(*partial, chunk...)
	cut := bytes.LastIndexByte(data, '\n')
	if cut < 0 {
		*partial = data
		return false, nil
	}
	complete := data[:cut]
	*partial = append([]byte(nil), data[cut+1:]...)

	for _, marker := range loginSuccessMarkers {
		if bytes.Contains(complete, marker) {
			return true, nil
		}
	}
	return false, nil
}
