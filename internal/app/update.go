package app

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const REPOSITORY = "robinskaba/rslnk"

type release struct {
	TagName string `json:"tag_name"`
	Assets  []struct {
		Name        string `json:"name"`
		DownloadURL string `json:"browser_download_url"`
		Digest      string `json:"digest"` // "sha256:<hex>"
	} `json:"assets"`
}

// Update replaces the installed executables with the ones from the latest release
// if it is newer than currentVersion. A "dev" build is always replaced
func Update(ctx context.Context, currentVersion string) (bool, string, error) {
	appDir, err := getAppDir()
	if err != nil {
		return false, "", err
	}
	binDir := filepath.Join(appDir, "bin")
	if _, err = os.Stat(filepath.Join(binDir, BACKGROUND_NAME)); err != nil {
		return false, "", ErrNotSetup
	}

	latest, err := latestRelease(ctx)
	if err != nil {
		return false, "", err
	}
	if currentVersion != "dev" && !isNewer(latest.TagName, currentVersion) {
		return false, latest.TagName, nil
	}

	var archive []byte
	for _, asset := range latest.Assets {
		if strings.HasSuffix(asset.Name, ".zip") {
			if archive, err = download(ctx, asset.DownloadURL, asset.Digest); err != nil {
				return false, "", err
			}
			break
		}
	}
	if archive == nil {
		return false, "", fmt.Errorf("release %s has no zip archive", latest.TagName)
	}

	if err = installFromArchive(archive, binDir); err != nil {
		return false, "", err
	}
	return true, latest.TagName, nil
}

// RemoveOldExecutables deletes the executables an update replaced. One still running
// cannot be deleted yet and is left for a later launch
func RemoveOldExecutables() {
	appDir, err := getAppDir()
	if err != nil {
		return
	}
	old, _ := filepath.Glob(filepath.Join(appDir, "bin", ".*.old"))
	for _, file := range old {
		os.Remove(file)
	}
}

func latestRelease(ctx context.Context) (*release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.github.com/repos/"+REPOSITORY+"/releases/latest", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", APP_NAME)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetching the latest release failed: %s", resp.Status)
	}

	latest := &release{}
	if err = json.NewDecoder(resp.Body).Decode(latest); err != nil {
		return nil, err
	}
	return latest, nil
}

// download fetches a release asset, checking it against its digest when GitHub provides one
func download(ctx context.Context, url, digest string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", APP_NAME)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("downloading the release failed: %s", resp.Status)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	if want, ok := strings.CutPrefix(digest, "sha256:"); ok {
		sum := sha256.Sum256(data)
		if !strings.EqualFold(hex.EncodeToString(sum[:]), want) {
			return nil, fmt.Errorf("downloaded release does not match its checksum")
		}
	}
	return data, nil
}

// installFromArchive puts the executables of a release archive in binDir under their installed names.
// Running executables cannot be overwritten on Windows but can be renamed, so each one in place is moved
// aside first and removed on a later launch
func installFromArchive(archive []byte, binDir string) error {
	zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		return err
	}

	// write every new executable before replacing any, so a failure leaves the install untouched
	var written []string
	defer func() {
		for _, file := range written {
			os.Remove(file)
		}
	}()
	targets := make(map[string]string) // new file -> installed file
	for releaseName, installedName := range TARGET_EXE_NAMES {
		entry := findEntry(zr, releaseName)
		if entry == nil {
			return fmt.Errorf("release archive is missing %s", releaseName)
		}
		newFile := filepath.Join(binDir, installedName+".new")
		if err = extract(entry, newFile); err != nil {
			return err
		}
		written = append(written, newFile)
		targets[newFile] = filepath.Join(binDir, installedName)
	}

	stamp := strconv.FormatInt(time.Now().UnixNano(), 10)
	replaced := make(map[string]string) // installed file -> previous executable moved aside
	for newFile, target := range targets {
		old := filepath.Join(binDir, fmt.Sprintf(".%s.%s.old", filepath.Base(target), stamp))
		if err = os.Rename(target, old); err != nil && !os.IsNotExist(err) {
			break
		}
		replaced[target] = old
		if err = os.Rename(newFile, target); err != nil {
			break
		}
	}
	if err != nil {
		// put the previous executables back rather than leave a mix of versions
		for target, old := range replaced {
			os.Remove(target)
			os.Rename(old, target)
		}
		return err
	}
	return nil
}

func findEntry(zr *zip.Reader, name string) *zip.File {
	for _, f := range zr.File {
		if filepath.Base(f.Name) == name {
			return f
		}
	}
	return nil
}

func extract(entry *zip.File, target string) error {
	src, err := entry.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	dst, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0755)
	if err != nil {
		return err
	}
	_, err = io.Copy(dst, src)
	if closeErr := dst.Close(); err == nil {
		err = closeErr
	}
	return err
}

// isNewer reports whether version a is newer than version b, both as "v1.2.3" or "1.2.3"
func isNewer(a, b string) bool {
	pa, pb := parseVersion(a), parseVersion(b)
	for i := range pa {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parseVersion(version string) [3]int {
	var parts [3]int
	version, _, _ = strings.Cut(strings.TrimPrefix(version, "v"), "-") // drop pre-release suffix
	for i, part := range strings.SplitN(version, ".", 3) {
		parts[i], _ = strconv.Atoi(part)
	}
	return parts
}
