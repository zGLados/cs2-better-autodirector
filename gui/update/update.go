// Package update checks GitHub for a newer release and downloads its installer.
// It has no app dependencies so it can be tested on its own.
package update

import (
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
)

// InstallerName is the release asset the one-click update downloads
const InstallerName = "CS2BetterAutoDirector-Setup.exe"

// Release is the part of a GitHub release the updater needs
type Release struct {
	Version         string // e.g. "0.4.1" (tag without the leading "v")
	ReleaseURL      string // release page with the notes
	InstallerURL    string // download URL of the installer ("" if the release has none)
	InstallerSize   int64
	InstallerSHA256 string // hex, from GitHub's asset digest ("" if GitHub sent none)
}

type githubRelease struct {
	TagName    string `json:"tag_name"`
	HTMLURL    string `json:"html_url"`
	Draft      bool   `json:"draft"`
	Prerelease bool   `json:"prerelease"`
	Assets     []struct {
		Name               string `json:"name"`
		Size               int64  `json:"size"`
		BrowserDownloadURL string `json:"browser_download_url"`
		Digest             string `json:"digest"` // "sha256:<hex>"
	} `json:"assets"`
}

// Latest fetches the latest release from the GitHub API URL
// (https://api.github.com/repos/<owner>/<repo>/releases/latest).
func Latest(ctx context.Context, client *http.Client, apiURL, userAgent string) (*Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub answered %s", resp.Status)
	}

	var gr githubRelease
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&gr); err != nil {
		return nil, fmt.Errorf("invalid release data: %w", err)
	}
	if gr.Draft || gr.Prerelease || gr.TagName == "" {
		return nil, fmt.Errorf("no published release")
	}

	rel := &Release{
		Version:    strings.TrimPrefix(gr.TagName, "v"),
		ReleaseURL: gr.HTMLURL,
	}
	for _, a := range gr.Assets {
		if a.Name == InstallerName {
			rel.InstallerURL = a.BrowserDownloadURL
			rel.InstallerSize = a.Size
			if strings.HasPrefix(a.Digest, "sha256:") {
				rel.InstallerSHA256 = strings.ToLower(strings.TrimPrefix(a.Digest, "sha256:"))
			}
		}
	}
	return rel, nil
}

// IsNewer reports whether version latest is newer than current.
// Versions are "MAJOR.MINOR.PATCH" with an optional suffix ("0.4.1-dev+abc123");
// a version with a suffix is older than the same version without one.
// Unparsable versions (e.g. "dev") are never considered older or newer.
func IsNewer(latest, current string) bool {
	l, lsuf, ok1 := parse(latest)
	c, csuf, ok2 := parse(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := 0; i < 3; i++ {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return lsuf == "" && csuf != ""
}

func parse(v string) ([3]int, string, bool) {
	var out [3]int
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	suffix := ""
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v, suffix = v[:i], v[i:]
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return out, "", false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, "", false
		}
		out[i] = n
	}
	return out, suffix, true
}

// Download saves the release's installer into dir and verifies it.
// The URL must start with allowedPrefix (our own GitHub release downloads),
// the size must match and, if GitHub sent a digest, the SHA-256 too.
func Download(ctx context.Context, client *http.Client, rel *Release, dir, allowedPrefix, userAgent string) (string, error) {
	if rel == nil || rel.InstallerURL == "" {
		return "", fmt.Errorf("the release has no installer")
	}
	if !strings.HasPrefix(rel.InstallerURL, allowedPrefix) {
		return "", fmt.Errorf("unexpected download URL: %s", rel.InstallerURL)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rel.InstallerURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download failed: %s", resp.Status)
	}

	path := filepath.Join(dir, InstallerName)
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	limit := rel.InstallerSize + 1
	if rel.InstallerSize <= 0 {
		limit = 200 << 20
	}
	n, err := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, limit))
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
		return "", fmt.Errorf("download failed: %w", err)
	}
	if rel.InstallerSize > 0 && n != rel.InstallerSize {
		os.Remove(path)
		return "", fmt.Errorf("download incomplete (%d of %d bytes)", n, rel.InstallerSize)
	}
	if rel.InstallerSHA256 != "" && hex.EncodeToString(h.Sum(nil)) != rel.InstallerSHA256 {
		os.Remove(path)
		return "", fmt.Errorf("checksum of the downloaded installer does not match")
	}
	return path, nil
}
