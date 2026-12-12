package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const storageName = "Windscribe Analyzer"

type storagePaths struct{ Data, Config, Cache, Documents string }

// Relative XDG paths are invalid and must be ignored, per the XDG spec.
func xdgBase(value, fallback string) string {
	if filepath.IsAbs(value) {
		return filepath.Clean(value)
	}
	return fallback
}

func resolveStorage() (storagePaths, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return storagePaths{}, err
	}
	if !filepath.IsAbs(home) {
		return storagePaths{}, fmt.Errorf("invalid home directory")
	}
	var p storagePaths
	switch runtime.GOOS {
	case "darwin":
		p.Data = filepath.Join(home, "Library", "Application Support", storageName)
		p.Config = p.Data
		p.Cache = filepath.Join(home, "Library", "Caches", storageName)
	case "windows":
		local, roaming, err := windowsStorageBases()
		if err != nil {
			return p, err
		}
		p.Data = filepath.Join(local, storageName)
		p.Config = filepath.Join(roaming, storageName)
		p.Cache = filepath.Join(local, storageName, "Cache")
	case "linux":
		p.Data = filepath.Join(xdgBase(os.Getenv("XDG_DATA_HOME"), filepath.Join(home, ".local", "share")), "windscribe-analyzer")
		p.Config = filepath.Join(xdgBase(os.Getenv("XDG_CONFIG_HOME"), filepath.Join(home, ".config")), "windscribe-analyzer")
		p.Cache = filepath.Join(xdgBase(os.Getenv("XDG_CACHE_HOME"), filepath.Join(home, ".cache")), "windscribe-analyzer")
	default:
		return p, fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
	p.Documents = platformDocuments(home)
	for _, dir := range []string{p.Data, p.Config, p.Cache, p.Documents} {
		if !filepath.IsAbs(dir) {
			return p, fmt.Errorf("invalid storage path: %q", dir)
		}
	}
	return p, nil
}

func (p storagePaths) prepare() error {
	for _, dir := range []string{p.Data, p.Config, p.Cache} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return fmt.Errorf("create %s: %w", dir, err)
		}
	}
	return nil
}
func (p storagePaths) reportsDir() string { return filepath.Join(p.Cache, "Reports") }
func reportFilename() string {
	return "Windscribe_Results_" + time.Now().Format("2006-01-02_15-04-05") + ".xlsx"
}

// Separate temporary directories prevent same-second reports from overwriting one another.
func (p storagePaths) newReportPath() (string, error) {
	if err := os.MkdirAll(p.reportsDir(), 0700); err != nil {
		return "", err
	}
	dir, err := os.MkdirTemp(p.reportsDir(), "session-")
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, reportFilename()), nil
}

func automaticReportPath() (string, error) {
	p, err := resolveStorage()
	if err != nil {
		return "", err
	}
	return p.newReportPath()
}

// Export the exact generated workbook without replacing an existing user file.
func saveReportCopy(source, destination string) error {
	if !filepath.IsAbs(destination) || !strings.EqualFold(filepath.Ext(destination), ".xlsx") {
		return fmt.Errorf("expected an absolute Excel workbook destination")
	}
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("report is not a regular file")
	}
	out, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if os.IsExist(err) {
		return fmt.Errorf("report already exists; choose a different filename: %s", destination)
	}
	if err != nil {
		return err
	}
	if _, err = io.Copy(out, in); err == nil {
		err = out.Sync()
	}
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(destination)
		return err
	}
	return nil
}

// Write a temporary file and replace app-owned JSON; never write inside an app bundle.
func writeAppJSON(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".ws-analyzer-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func allowedUISetting(k string) bool {
	switch k {
	case "ws_network_country", "ws_network_isp", "ws_lang", "ws_custom_cli_enabled", "ws_custom_cli_path", "ws_tour_done", "windscribe_custom_countries":
		return true
	}
	return strings.HasPrefix(k, "windscribe_custom_ops_") && len(k) <= 512
}
func (a *App) GetUISettings() (map[string]string, error) {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	return a.readUISettings()
}
func (a *App) readUISettings() (map[string]string, error) {
	p := filepath.Join(a.paths.Config, "settings.json")
	b, err := os.ReadFile(p)
	if os.IsNotExist(err) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var values map[string]string
	if err = json.Unmarshal(b, &values); err != nil {
		return nil, err
	}
	if values == nil {
		values = map[string]string{}
	}
	return values, nil
}
func (a *App) SetUISetting(key string, value string, remove bool) error {
	if !allowedUISetting(key) {
		return fmt.Errorf("unsupported setting key")
	}
	if len(value) > 65536 {
		return fmt.Errorf("setting too large")
	}
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	values, err := a.readUISettings()
	if err != nil {
		return err
	}
	if remove {
		delete(values, key)
	} else {
		values[key] = value
	}
	data, err := json.MarshalIndent(values, "", "  ")
	if err != nil {
		return err
	}
	return writeAppJSON(filepath.Join(a.paths.Config, "settings.json"), data)
}
