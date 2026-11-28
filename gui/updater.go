package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"cs2-autodirector-gui/update"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

const (
	releasesAPI    = "https://api.github.com/repos/zGLados/cs2-better-autodirector/releases/latest"
	downloadPrefix = "https://github.com/zGLados/cs2-better-autodirector/releases/download/"
)

// UpdateInfo is the result of the update check for the frontend
type UpdateInfo struct {
	CurrentVersion string
	LatestVersion  string
	Available      bool   // a newer release exists
	CanInstall     bool   // one-click update possible (installed version + installer asset)
	ReleaseURL     string // release page with the notes
	Checked        bool   // the check ran (false: disabled, local build or not run yet)
	Error          string // why the check failed (shown in the log only)
}

func userAgent() string { return "cs2-better-autodirector/" + Version }

// GetVersion returns the app version ("dev" for local builds)
func (a *App) GetVersion() string { return Version }

// CheckForUpdate asks GitHub once per app start for the latest release.
// Skipped for local builds and when disabled in the settings.
func (a *App) CheckForUpdate() UpdateInfo {
	a.updateMu.Lock()
	defer a.updateMu.Unlock()
	if a.updateInfo != nil {
		return *a.updateInfo
	}

	info := UpdateInfo{CurrentVersion: Version}
	if Version == "dev" {
		return info // local build: nothing to compare, don't cache (no network)
	}
	if a.GetSettings().DisableUpdateCheck {
		return info
	}

	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	rel, err := update.Latest(ctx, &http.Client{}, releasesAPI, userAgent())
	info.Checked = true
	if err != nil {
		info.Error = err.Error()
		LogInfo("Update check failed: %v", err)
	} else {
		info.LatestVersion = rel.Version
		info.ReleaseURL = rel.ReleaseURL
		info.Available = update.IsNewer(rel.Version, Version)
		info.CanInstall = info.Available && rel.InstallerURL != "" && isInstalled()
		a.latestRelease = rel
		if info.Available {
			LogInfo("🎉 Update available: %s (installed: %s)", rel.Version, Version)
		} else {
			LogVerbose("Up to date (%s)", Version)
		}
	}
	a.updateInfo = &info
	return info
}

// InstallUpdate downloads the installer of the latest release, starts it
// silently and quits the app. The installer updates the existing
// installation (same folder and install mode) and starts the app again.
func (a *App) InstallUpdate() error {
	a.updateMu.Lock()
	rel, info := a.latestRelease, a.updateInfo
	a.updateMu.Unlock()
	if rel == nil || info == nil || !info.CanInstall {
		return fmt.Errorf("no update to install")
	}

	dir, err := os.MkdirTemp("", "cs2-autodirector-update-")
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	LogInfo("⬇️  Downloading update %s...", rel.Version)
	path, err := update.Download(ctx, &http.Client{}, rel, dir, downloadPrefix, userAgent())
	if err != nil {
		return err
	}

	// /autoupdate=1 makes the installer start the app again when it is done
	cmd := exec.Command(path, "/SILENT", "/SP-", "/NOCANCEL", "/CLOSEAPPLICATIONS", "/autoupdate=1")
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not start the installer: %w", err)
	}
	LogInfo("🔄 Installer for %s started - closing the app", rel.Version)

	go func() {
		time.Sleep(500 * time.Millisecond)
		if a.ctx != nil {
			runtime.Quit(a.ctx)
		}
	}()
	return nil
}

// isInstalled reports whether the app runs from an installation made by the
// installer (it leaves its uninstaller next to the exe). Portable copies
// only get a download link.
func isInstalled() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	_, err = os.Stat(filepath.Join(filepath.Dir(exe), "unins000.exe"))
	return err == nil
}
