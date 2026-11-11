package manager

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	_config "github.com/justjundana/govman/internal/config"
	_downloader "github.com/justjundana/govman/internal/downloader"
	_golang "github.com/justjundana/govman/internal/golang"
	_logger "github.com/justjundana/govman/internal/logger"
)

// mockShell implements Shell interface for testing
type mockShell struct {
	name         string
	displayName  string
	configFile   string
	pathCommand  string
	setupCommand []string
	available    bool
	executeErr   error
	executeCalls int
	executedPath string
}

func (m *mockShell) Name() string {
	return m.name
}

func (m *mockShell) DisplayName() string {
	return m.displayName
}

func (m *mockShell) ConfigFile() string {
	return m.configFile
}

func (m *mockShell) PathCommand(path string) string {
	return m.pathCommand
}

func (m *mockShell) SetupCommands(binPath string) []string {
	return m.setupCommand
}

func (m *mockShell) IsAvailable() bool {
	return m.available
}

func (m *mockShell) ExecutePathCommand(path string) error {
	m.executeCalls++
	m.executedPath = path
	if m.executeErr != nil {
		return m.executeErr
	}
	fmt.Printf(`export PATH="%s:$PATH"`+"\n", path)
	return nil
}

func createTestConfig(t *testing.T) *_config.Config {
	tempDir := t.TempDir()
	originalWorkingDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get working directory: %v", err)
	}
	if err := os.Chdir(tempDir); err != nil {
		t.Fatalf("failed to enter test project directory: %v", err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(originalWorkingDir); err != nil {
			t.Errorf("failed to restore working directory: %v", err)
		}
	})

	// Mock the home directory so GetBinPath/GetCurrentSymlink resolve inside the
	// temporary directory. config.getHomeDir() reads USERPROFILE on Windows and
	// HOME everywhere else (internal/config/config.go), so both must be set or the
	// suite would operate on the real home directory on Windows.
	t.Setenv("HOME", tempDir)
	t.Setenv("USERPROFILE", tempDir)

	configFile := filepath.Join(tempDir, "config.yaml")
	config, err := _config.Load(configFile)
	if err != nil {
		t.Fatalf("failed to create test config: %v", err)
	}
	config.InstallDir = filepath.Join(tempDir, "versions")
	config.CacheDir = filepath.Join(tempDir, "cache")
	config.DefaultVersion = ""
	config.GoReleases.APIURL = "https://api.github.com/repos/golang/go/releases"
	config.GoReleases.CacheExpiry = 3600
	config.AutoSwitch = _config.AutoSwitchConfig{ProjectFile: ".govman-goversion"}

	// Create directories
	os.MkdirAll(config.InstallDir, 0755)
	os.MkdirAll(config.CacheDir, 0755)
	os.MkdirAll(config.GetBinPath(), 0755)

	return config
}

// goExeName returns the file name a managed Go executable must have on the
// current platform. On Windows exec.LookPath only resolves names carrying a
// PATHEXT extension and validateInstallation looks for bin\go.exe, so hand
// rolled fake toolchains have to use the suffix as well.
func goExeName() string {
	if runtime.GOOS == "windows" {
		return "go.exe"
	}
	return "go"
}

// currentSymlinkPath mirrors CurrentGlobal, which appends ".exe" to
// config.GetCurrentSymlink() on Windows before inspecting the link.
func currentSymlinkPath(config *_config.Config) string {
	symlinkPath := config.GetCurrentSymlink()
	if runtime.GOOS == "windows" && !strings.HasSuffix(symlinkPath, ".exe") {
		symlinkPath += ".exe"
	}
	return symlinkPath
}

func createInstalledVersion(t *testing.T, config *_config.Config, version string) string {
	t.Helper()
	versionDir := config.GetVersionDir(version)
	binDir := filepath.Join(versionDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatalf("failed to create test Go bin directory: %v", err)
	}
	goPath := filepath.Join(binDir, "go")
	if runtime.GOOS == "windows" {
		goPath += ".exe"
	}
	if err := os.WriteFile(goPath, []byte("#!/bin/sh\necho 'go version go"+version+" test/test'\n"), 0755); err != nil {
		t.Fatalf("failed to create test Go executable: %v", err)
	}
	gofmtPath := filepath.Join(binDir, "gofmt")
	if runtime.GOOS == "windows" {
		gofmtPath += ".exe"
	}
	if err := os.WriteFile(gofmtPath, []byte("#!/bin/sh\nexit 0\n"), 0755); err != nil {
		t.Fatalf("failed to create test gofmt executable: %v", err)
	}
	return goPath
}

func TestNewWithLogger(t *testing.T) {
	config := createTestConfig(t)
	injected := _logger.New()

	manager := NewWithLogger(config, injected)
	if manager.logger != injected {
		t.Fatal("NewWithLogger did not preserve the injected logger")
	}
	if manager.downloader == nil {
		t.Fatal("NewWithLogger did not initialize the downloader")
	}
	if fallback := NewWithLogger(config, nil); fallback.logger == nil {
		t.Fatal("NewWithLogger did not create a fallback logger")
	}
}

func TestLocalVersionCompatibilityAccessors(t *testing.T) {
	config := createTestConfig(t)
	manager := createTestManager(t, config)
	if err := os.WriteFile(config.AutoSwitch.ProjectFile, []byte(" 1.25.4\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if got := manager.getLocalVersionRaw(); got != "1.25.4" {
		t.Fatalf("getLocalVersionRaw()=%q", got)
	}
	if got := manager.GetLocalVersionRaw(); got != "1.25.4" {
		t.Fatalf("GetLocalVersionRaw()=%q", got)
	}
	if err := os.Remove(config.AutoSwitch.ProjectFile); err != nil {
		t.Fatal(err)
	}
	if got := manager.GetLocalVersionRaw(); got != "" {
		t.Fatalf("missing local version=%q", got)
	}
}

func createTestManager(t *testing.T, config *_config.Config) *Manager {
	return &Manager{
		config:     config,
		downloader: _downloader.New(config),
		logger:     _logger.New(),
		shell: &mockShell{
			name:         "bash",
			displayName:  "Bash",
			configFile:   "~/.bashrc",
			pathCommand:  `export PATH="$1:$PATH"`,
			setupCommand: []string{"# GOVMAN"},
			available:    true,
		},
	}
}

func TestManagerNew(t *testing.T) {
	tests := []struct {
		name           string
		setup          func() *_config.Config
		validateResult func(*testing.T, *Manager)
		wantErr        bool
	}{
		{
			name: "successful initialization",
			setup: func() *_config.Config {
				return createTestConfig(t)
			},
			validateResult: func(t *testing.T, m *Manager) {
				if m == nil {
					t.Fatal("New() returned nil")
				}
				if m.downloader == nil {
					t.Error("Manager downloader not initialized")
				}
				if m.shell == nil {
					t.Error("Manager shell not detected")
				}
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := tt.setup()
			manager := New(config)
			tt.validateResult(t, manager)
		})
	}
}

func TestManager_IsInstalled(t *testing.T) {
	tests := []struct {
		name    string
		version string
		setup   func(*_config.Config)
		want    bool
		wantErr bool
	}{
		{
			name:    "version not installed",
			version: "1.20.0",
			setup:   func(c *_config.Config) {},
			want:    false,
			wantErr: false,
		},
		{
			name:    "version installed",
			version: "1.20.0",
			setup: func(c *_config.Config) {
				createInstalledVersion(t, c, "1.20.0")
			},
			want:    true,
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			// Clean up any existing directories
			versionDir := config.GetVersionDir(tt.version)
			os.RemoveAll(versionDir)

			tt.setup(config)

			got := manager.IsInstalled(tt.version)
			if got != tt.want {
				t.Errorf("IsInstalled() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestManager_ListInstalled(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(*_config.Config)
		want          []string
		wantErr       bool
		skipOnWindows bool
	}{
		{
			name:    "no versions installed",
			setup:   func(c *_config.Config) {},
			want:    []string{},
			wantErr: false,
		},
		{
			name: "multiple versions installed",
			setup: func(c *_config.Config) {
				versions := []string{"1.19.0", "1.20.0", "1.18.0"}
				for _, version := range versions {
					createInstalledVersion(t, c, version)
				}
			},
			want:    []string{"1.20.0", "1.19.0", "1.18.0"}, // Should be sorted descending
			wantErr: false,
		},
		{
			name: "versions installed out of order",
			setup: func(c *_config.Config) {
				versions := []string{"1.19.0", "1.21.0", "1.20.0"}
				for _, v := range versions {
					createInstalledVersion(t, c, v)
				}
			},
			want:    []string{"1.21.0", "1.20.0", "1.19.0"},
			wantErr: false,
		},
		{
			name: "install directory read error",
			setup: func(c *_config.Config) {
				// Put a regular file where the install directory belongs so
				// os.ReadDir fails with ENOTDIR.
				os.RemoveAll(c.InstallDir)
				os.WriteFile(c.InstallDir, []byte("not a directory"), 0644)
			},
			want:    nil,
			wantErr: true,
			// Windows reports this as a not-exist error, which ListInstalled
			// deliberately treats as "no versions yet" and returns nil for. There is
			// no portable way to make os.ReadDir fail with anything else there.
			skipOnWindows: true,
		},
		{
			name: "mixed directories and files",
			setup: func(c *_config.Config) {
				// Create a directory that starts with "go"
				createInstalledVersion(t, c, "1.20.0")
				// Create a file that starts with "go"
				os.WriteFile(filepath.Join(c.InstallDir, "go.mod"), []byte("test"), 0644)
				// Create a directory that doesn't start with "go"
				os.MkdirAll(filepath.Join(c.InstallDir, "cache"), 0755)
			},
			want:    []string{"1.20.0"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipOnWindows && runtime.GOOS == "windows" {
				t.Skip("os.ReadDir of a non-directory reports a not-exist error on Windows, which ListInstalled maps to an empty result")
			}
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			// Clean up install directory
			os.RemoveAll(config.InstallDir)
			os.MkdirAll(config.InstallDir, 0755)

			tt.setup(config)

			got, err := manager.ListInstalled()
			if (err != nil) != tt.wantErr {
				t.Errorf("ListInstalled() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if len(got) != len(tt.want) {
				t.Errorf("ListInstalled() = %v, want %v", got, tt.want)
				return
			}

			for i, want := range tt.want {
				if i >= len(got) || got[i] != want {
					t.Errorf("ListInstalled() version at index %d = %s, want %s", i, got[i], want)
				}
			}
		})
	}
}

func TestManager_Current(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*_config.Config)
		want    string
		wantErr bool
	}{
		{
			name: "no active version - uses system go",
			setup: func(c *_config.Config) {
				// No setup needed, uses system Go
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "global version active",
			setup: func(c *_config.Config) {
				version := "1.20.0"
				versionDir := c.GetVersionDir(version)
				binDir := filepath.Join(versionDir, "bin")
				os.MkdirAll(binDir, 0755)

				// Create a go binary that reports the correct version
				goPath := filepath.Join(binDir, goExeName())
				os.WriteFile(goPath, []byte("#!/bin/sh\necho 'go version go"+version+" test/test'\n"), 0755)

				// Create symlink; both the link and its target need the platform
				// specific executable name for CurrentGlobal to accept them.
				os.Symlink(goPath, currentSymlinkPath(c))

				// Temporarily replace PATH to use the test go binary
				os.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
			},
			want:    "1.20.0",
			wantErr: false,
		},
		{
			name: "local version specified",
			setup: func(c *_config.Config) {
				version := "1.19.0"
				versionDir := c.GetVersionDir(version)
				binDir := filepath.Join(versionDir, "bin")
				os.MkdirAll(binDir, 0755)

				// Create a go binary that reports the correct version
				goPath := filepath.Join(binDir, goExeName())
				os.WriteFile(goPath, []byte("#!/bin/sh\necho 'go version go"+version+" test/test'\n"), 0755)

				// Temporarily replace PATH to use the test go binary
				os.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

				// Write local version file
				os.WriteFile(c.AutoSwitch.ProjectFile, []byte(version), 0644)
			},
			want:    "1.19.0",
			wantErr: false,
		},
		{
			name: "session version check fails",
			setup: func(c *_config.Config) {
				// Set PATH to non-existent directory so go command fails
				os.Setenv("PATH", "/nonexistent/path")
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "local version not installed",
			setup: func(c *_config.Config) {
				version := "1.19.0"
				// Write local version file but don't install the version
				os.WriteFile(c.AutoSwitch.ProjectFile, []byte(version), 0644)
				// Set PATH to non-existent directory so session check fails
				os.Setenv("PATH", "/nonexistent/path")
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "session version not managed by govman",
			setup: func(c *_config.Config) {
				// Create a fake go outside the managed install root. The name must
				// carry the platform suffix or exec.LookPath would ignore it on
				// Windows and silently fall through to the host toolchain.
				binDir := filepath.Join(c.GetBinPath(), "systemgo")
				os.MkdirAll(binDir, 0755)
				goPath := filepath.Join(binDir, goExeName())
				os.WriteFile(goPath, []byte("#!/bin/sh\necho 'go version go1.99.0 test/test'\n"), 0755)
				os.Chmod(goPath, 0755)
				os.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
			},
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalPath := os.Getenv("PATH")
			defer os.Setenv("PATH", originalPath)
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			// Clean up
			os.RemoveAll(config.InstallDir)
			os.RemoveAll(config.GetBinPath())
			os.Remove(config.AutoSwitch.ProjectFile)
			os.MkdirAll(config.InstallDir, 0755)
			os.MkdirAll(config.GetBinPath(), 0755)

			tt.setup(config)

			got, err := manager.Current()
			if (err != nil) != tt.wantErr {
				t.Errorf("Current() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.want {
				t.Errorf("Current() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestManager_CurrentGlobal(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*_config.Config)
		want    string
		wantErr bool
	}{
		{
			name:    "no symlink exists",
			setup:   func(c *_config.Config) {},
			want:    "",
			wantErr: true,
		},
		{
			name: "valid symlink",
			setup: func(c *_config.Config) {
				version := "1.20.0"
				versionDir := c.GetVersionDir(version)
				binDir := filepath.Join(versionDir, "bin")
				os.MkdirAll(binDir, 0755)

				// Create go executable
				goPath := filepath.Join(binDir, goExeName())
				os.WriteFile(goPath, []byte("#!/bin/sh\necho 'go version go"+version+" test/test'\n"), 0755)

				// Create symlink
				os.Symlink(goPath, currentSymlinkPath(c))
			},
			want:    "1.20.0",
			wantErr: false,
		},
		{
			name: "symlink points to non-existent version",
			setup: func(c *_config.Config) {
				version := "1.20.0"
				versionDir := c.GetVersionDir(version)
				targetPath := filepath.Join(versionDir, "bin", goExeName())

				// Create symlink but don't create the version directory
				os.Symlink(targetPath, currentSymlinkPath(c))
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "symlink is not a symlink",
			setup: func(c *_config.Config) {
				// Create a regular file instead of a symlink
				os.WriteFile(currentSymlinkPath(c), []byte("not a symlink"), 0644)
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "symlink target format invalid",
			setup: func(c *_config.Config) {
				// Create symlink pointing to invalid path
				os.Symlink("/invalid/path/go", currentSymlinkPath(c))
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "go executable missing",
			setup: func(c *_config.Config) {
				version := "1.20.0"
				versionDir := c.GetVersionDir(version)
				binDir := filepath.Join(versionDir, "bin")
				os.MkdirAll(binDir, 0755)

				// Create symlink but don't create the go executable
				os.Symlink(filepath.Join(binDir, goExeName()), currentSymlinkPath(c))
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "install directory contains version-like path segment",
			setup: func(c *_config.Config) {
				// A parent directory may legitimately look like a Go version
				// (for example "go1.2-cache"). Only the final version/bin/go
				// component should be used for version extraction.
				c.InstallDir = filepath.Join(filepath.Dir(c.InstallDir), "go1.2-cache", "versions")
				version := "1.20.0"
				versionDir := c.GetVersionDir(version)
				binDir := filepath.Join(versionDir, "bin")
				os.MkdirAll(binDir, 0755)

				goPath := filepath.Join(binDir, goExeName())
				os.WriteFile(goPath, []byte("#!/bin/sh\necho 'go version go"+version+" test/test'\n"), 0755)
				os.Symlink(goPath, currentSymlinkPath(c))
			},
			want:    "1.20.0",
			wantErr: false,
		},
		{
			name: "no symlink and no default version",
			setup: func(c *_config.Config) {
				// Ensure no symlink exists
				os.Remove(c.GetCurrentSymlink())
				c.DefaultVersion = ""
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "default version not installed",
			setup: func(c *_config.Config) {
				// Set default version but do not install it
				c.DefaultVersion = "1.20.0"
				os.Remove(c.GetCurrentSymlink())
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "default version installed but symlink missing",
			setup: func(c *_config.Config) {
				version := "1.20.0"
				c.DefaultVersion = version
				versionDir := c.GetVersionDir(version)
				os.MkdirAll(filepath.Join(versionDir, "bin"), 0755)
				os.Remove(c.GetCurrentSymlink())
			},
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			// Clean up
			os.RemoveAll(config.InstallDir)
			os.RemoveAll(config.GetBinPath())
			os.MkdirAll(config.InstallDir, 0755)
			os.MkdirAll(config.GetBinPath(), 0755)

			tt.setup(config)

			got, err := manager.CurrentGlobal()
			if (err != nil) != tt.wantErr {
				t.Errorf("CurrentGlobal() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.want {
				t.Errorf("CurrentGlobal() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestManager_Use(t *testing.T) {
	tests := []struct {
		name          string
		version       string
		setDefault    bool
		setLocal      bool
		setup         func(*testing.T, *_config.Config)
		wantErr       bool
		skipOnWindows bool
	}{
		{
			name:       "use for session only",
			version:    "1.20.0",
			setDefault: false,
			setLocal:   false,
			setup: func(t *testing.T, c *_config.Config) {
				createInstalledVersion(t, c, "1.20.0")
			},
			wantErr: false,
		},
		{
			name:       "set as default",
			version:    "1.20.0",
			setDefault: true,
			setLocal:   false,
			setup: func(t *testing.T, c *_config.Config) {
				createInstalledVersion(t, c, "1.20.0")
			},
			wantErr: false,
		},
		{
			name:       "set local version",
			version:    "1.20.0",
			setDefault: false,
			setLocal:   true,
			setup: func(t *testing.T, c *_config.Config) {
				createInstalledVersion(t, c, "1.20.0")
			},
			wantErr: false,
		},
		{
			name:       "use non-installed version",
			version:    "1.19.0",
			setDefault: false,
			setLocal:   false,
			setup:      func(*testing.T, *_config.Config) {},
			wantErr:    true,
		},
		{
			name:       "use default when CurrentGlobal fails",
			version:    "default",
			setDefault: false,
			setLocal:   false,
			setup:      func(*testing.T, *_config.Config) {},
			wantErr:    true,
		},
		{
			name:       "set local version with write failure",
			version:    "1.20.0",
			setDefault: false,
			setLocal:   true,
			setup: func(t *testing.T, c *_config.Config) {
				createInstalledVersion(t, c, "1.20.0")

				// Put a directory where the project file belongs so snapshotFile
				// refuses to touch it. Unlike a read-only parent directory this
				// fails on Windows too, where the read-only attribute is ignored
				// for directories.
				os.MkdirAll(c.AutoSwitch.ProjectFile, 0755)
			},
			wantErr: true,
		},
		{
			name:       "set as default with createSymlink failure",
			version:    "1.20.0",
			setDefault: true,
			setLocal:   false,
			setup: func(t *testing.T, c *_config.Config) {
				createInstalledVersion(t, c, "1.20.0")

				// Occupy the toolchain destination with a regular file so link
				// activation is refused on every platform.
				os.MkdirAll(c.GetBinPath(), 0755)
				os.WriteFile(filepath.Join(c.GetBinPath(), goExeName()), []byte("user file"), 0644)
			},
			wantErr: true,
		},
		{
			// Keeps validateInstallation's stat-failure branch covered. Only a
			// read-only parent makes Lstat fail with EACCES, and Windows ignores
			// the read-only attribute on directories.
			name:       "set local version with unreadable version directory",
			version:    "1.20.0",
			setDefault: false,
			setLocal:   true,
			setup: func(t *testing.T, c *_config.Config) {
				createInstalledVersion(t, c, "1.20.0")

				versionsDir := filepath.Dir(c.ConfigPath())
				os.Chmod(versionsDir, 0444)
				t.Cleanup(func() { os.Chmod(versionsDir, 0755) })
			},
			wantErr:       true,
			skipOnWindows: true,
		},
		{
			// Keeps snapshotToolchainLinks' stat-failure branch covered: ReadDir
			// still succeeds on a 0444 directory but Lstat of each entry fails.
			name:       "set as default with unreadable bin directory",
			version:    "1.20.0",
			setDefault: true,
			setLocal:   false,
			setup: func(t *testing.T, c *_config.Config) {
				createInstalledVersion(t, c, "1.20.0")

				binPath := c.GetBinPath()
				os.Chmod(binPath, 0444)
				t.Cleanup(func() { os.Chmod(binPath, 0755) })
			},
			wantErr:       true,
			skipOnWindows: true,
		},
		{
			name:       "use default that is installed",
			version:    "default",
			setDefault: false,
			setLocal:   false,
			setup: func(t *testing.T, c *_config.Config) {
				c.DefaultVersion = "1.20.0"
				goPath := createInstalledVersion(t, c, "1.20.0")

				// Create symlink so CurrentGlobal() works
				os.Symlink(goPath, currentSymlinkPath(c))
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.skipOnWindows && runtime.GOOS == "windows" {
				t.Skip("os.Chmod only toggles FILE_ATTRIBUTE_READONLY, which Windows ignores on directories")
			}
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			// Clean up
			os.Remove(config.AutoSwitch.ProjectFile)

			tt.setup(t, config)

			err := manager.Use(tt.version, tt.setDefault, tt.setLocal)
			if (err != nil) != tt.wantErr {
				t.Errorf("Use() error = %v, wantErr %v", err, tt.wantErr)
			}

			// Verify local version was set if requested and no error
			if tt.setLocal && !tt.wantErr {
				localVersion := manager.getLocalVersion()
				if localVersion != tt.version {
					t.Errorf("Local version = %v, want %v", localVersion, tt.version)
				}
			}
		})
	}
}

func TestManager_Install(t *testing.T) {
	tests := []struct {
		name    string
		version string
		setup   func(*_config.Config)
		wantErr bool
	}{
		{
			name:    "install new version (network failure expected)",
			version: "1.20.0",
			setup:   func(c *_config.Config) {},
			wantErr: true, // Will fail because no actual download URL available in test
		},
		{
			name:    "install already installed version",
			version: "1.20.0",
			setup: func(c *_config.Config) {
				versionDir := c.GetVersionDir("1.20.0")
				os.MkdirAll(versionDir, 0755)
			},
			wantErr: true,
		},
		{
			name:    "install with resolveVersion failure",
			version: "latest",
			setup: func(c *_config.Config) {
				c.GoReleases.APIURL = "invalid://url"
			},
			wantErr: true,
		},
		{
			name:    "install with GetDownloadURL failure",
			version: "1.19.0",
			setup:   func(c *_config.Config) {},
			wantErr: true,
		},
		{
			name:    "install exact version that is not already installed",
			version: "1.21.0",
			setup:   func(c *_config.Config) {},
			wantErr: true, // Fails due to no download URL
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			tt.setup(config)

			err := manager.Install(tt.version)
			if (err != nil) != tt.wantErr {
				t.Errorf("Install() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestManager_Uninstall(t *testing.T) {
	tests := []struct {
		name    string
		version string
		setup   func(*_config.Config)
		wantErr bool
	}{
		{
			name:    "uninstall installed version",
			version: "1.20.0",
			setup: func(c *_config.Config) {
				versionDir := c.GetVersionDir("1.20.0")
				os.MkdirAll(versionDir, 0755)
			},
			wantErr: false,
		},
		{
			name:    "uninstall non-installed version",
			version: "1.20.0",
			setup:   func(c *_config.Config) {},
			wantErr: true,
		},
		{
			name:    "uninstall currently active version",
			version: "1.20.0",
			setup: func(c *_config.Config) {
				version := "1.20.0"
				versionDir := c.GetVersionDir(version)
				binDir := filepath.Join(versionDir, "bin")
				os.MkdirAll(binDir, 0755)

				// Create go binary with the platform specific name so that
				// exec.LookPath and validateInstallation both accept it
				goPath := filepath.Join(binDir, goExeName())
				os.WriteFile(goPath, []byte("#!/bin/sh\necho 'go version go"+version+" test/test'\n"), 0755)

				// Create symlink to make it current
				os.Symlink(goPath, currentSymlinkPath(c))

				// Set as current by mocking go command path
				os.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalPath := os.Getenv("PATH")
			defer os.Setenv("PATH", originalPath)
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			// Clean up
			versionDir := config.GetVersionDir(tt.version)
			os.RemoveAll(versionDir)

			tt.setup(config)

			err := manager.Uninstall(tt.version)
			if (err != nil) != tt.wantErr {
				t.Errorf("Uninstall() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestManager_Clean(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*_config.Config)
		wantErr bool
	}{
		{
			name: "clean cache successfully",
			setup: func(c *_config.Config) {
				// Create some files in cache
				cacheFile := filepath.Join(c.CacheDir, "test.txt")
				os.WriteFile(cacheFile, []byte("test"), 0644)
			},
			wantErr: false,
		},
		{
			name: "clean cache with recreation failure",
			setup: func(c *_config.Config) {
				// Route the cache directory through a regular file. Removing and
				// recreating it then fails with ENOTDIR on every platform, whereas
				// a read-only parent directory is not enforced on Windows.
				blocker := filepath.Join(filepath.Dir(c.CacheDir), "cache-blocker")
				os.WriteFile(blocker, []byte("not a directory"), 0644)
				c.CacheDir = filepath.Join(blocker, "cache")
			},
			wantErr: true,
		},
		{
			name: "clean empty cache directory",
			setup: func(c *_config.Config) {
				// Cache directory already exists but is empty
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			// Clean up
			os.RemoveAll(config.CacheDir)
			parentDir := filepath.Dir(config.CacheDir)
			os.MkdirAll(parentDir, 0755)
			os.MkdirAll(config.CacheDir, 0755)

			tt.setup(config)

			err := manager.Clean()
			if (err != nil) != tt.wantErr {
				t.Errorf("Clean() error = %v, wantErr %v", err, tt.wantErr)
			}

			// For success case, verify cache directory exists and is empty
			if !tt.wantErr {
				if _, err := os.Stat(config.CacheDir); os.IsNotExist(err) {
					t.Error("Cache directory was not recreated")
				}
			}
		})
	}
}

func TestManager_DefaultVersion(t *testing.T) {
	tests := []struct {
		name    string
		setup   func() *_config.Config
		want    string
		wantErr bool
	}{
		{
			name: "get default version",
			setup: func() *_config.Config {
				config := createTestConfig(t)
				config.DefaultVersion = "1.20.0"
				return config
			},
			want:    "1.20.0",
			wantErr: false,
		},
		{
			name: "no default version set",
			setup: func() *_config.Config {
				config := createTestConfig(t)
				config.DefaultVersion = ""
				return config
			},
			want:    "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := tt.setup()
			manager := createTestManager(t, config)

			got := manager.DefaultVersion()
			if got != tt.want {
				t.Errorf("DefaultVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestManager_setLocalVersion(t *testing.T) {
	tests := []struct {
		name    string
		version string
		setup   func(*_config.Config)
		wantErr bool
	}{
		{
			name:    "set local version successfully",
			version: "1.20.0",
			setup:   func(c *_config.Config) {},
			wantErr: false,
		},
		{
			name:    "set local version with write permission failure",
			version: "1.20.0",
			setup: func(c *_config.Config) {
				// Put a regular file where the project file's parent belongs so
				// writeFileAtomic's os.MkdirAll fails with ENOTDIR. A read-only
				// parent would not fail on Windows, which ignores the read-only
				// attribute on directories.
				blocker := filepath.Join(filepath.Dir(c.ConfigPath()), "blocker")
				os.WriteFile(blocker, []byte("not a directory"), 0644)
				c.AutoSwitch.ProjectFile = filepath.Join(blocker, ".govman-goversion")
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			tt.setup(config)

			err := manager.setLocalVersion(tt.version)
			if (err != nil) != tt.wantErr {
				t.Errorf("setLocalVersion() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// Check that file was created with correct content
			if !tt.wantErr {
				data, err := os.ReadFile(config.AutoSwitch.ProjectFile)
				if err != nil {
					t.Errorf("Failed to read local version file: %v", err)
				}

				if strings.TrimSpace(string(data)) != tt.version {
					t.Errorf("File content = %s, want %s", string(data), tt.version)
				}
			}
		})
	}
}

func TestManager_getLocalVersion(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*_config.Config)
		want    string
		wantErr bool
	}{
		{
			name:    "no local version file",
			setup:   func(c *_config.Config) {},
			want:    "",
			wantErr: false,
		},
		{
			name: "local version file exists with matching installed version",
			setup: func(c *_config.Config) {
				version := "1.19.0"
				createInstalledVersion(t, c, version)
				// Write the local version file
				os.WriteFile(c.AutoSwitch.ProjectFile, []byte(version), 0644)
			},
			want:    "1.19.0",
			wantErr: false,
		},
		{
			name: "local version file with whitespace and matching installed version",
			setup: func(c *_config.Config) {
				version := "1.19.0"
				createInstalledVersion(t, c, version)
				// Write the local version file with whitespace
				versionWithWhitespace := "  1.19.0  \n"
				os.WriteFile(c.AutoSwitch.ProjectFile, []byte(versionWithWhitespace), 0644)
			},
			want:    "1.19.0",
			wantErr: false,
		},
		{
			name: "local version file exists but no matching installed version",
			setup: func(c *_config.Config) {
				// Write local version file without installing the version
				os.WriteFile(c.AutoSwitch.ProjectFile, []byte("1.19.0"), 0644)
			},
			want:    "",
			wantErr: false,
		},
		{
			name: "local latest alias resolves to newest installed version",
			setup: func(c *_config.Config) {
				createInstalledVersion(t, c, "1.19.0")
				createInstalledVersion(t, c, "1.20.0")
				os.WriteFile(c.AutoSwitch.ProjectFile, []byte("latest\n"), 0644)
			},
			want:    "1.20.0",
			wantErr: false,
		},
		{
			name: "local stable alias resolves to newest installed version",
			setup: func(c *_config.Config) {
				createInstalledVersion(t, c, "1.19.0")
				createInstalledVersion(t, c, "1.20.0")
				os.WriteFile(c.AutoSwitch.ProjectFile, []byte("stable\n"), 0644)
			},
			want:    "1.20.0",
			wantErr: false,
		},
		{
			name: "local latest alias skips prerelease",
			setup: func(c *_config.Config) {
				createInstalledVersion(t, c, "1.26.1")
				createInstalledVersion(t, c, "1.27rc1")
				os.WriteFile(c.AutoSwitch.ProjectFile, []byte("latest\n"), 0644)
			},
			want:    "1.26.1",
			wantErr: false,
		},
		{
			name: "local stable alias skips prerelease",
			setup: func(c *_config.Config) {
				createInstalledVersion(t, c, "1.26.1")
				createInstalledVersion(t, c, "1.27rc1")
				os.WriteFile(c.AutoSwitch.ProjectFile, []byte("stable\n"), 0644)
			},
			want:    "1.26.1",
			wantErr: false,
		},
		{
			name: "local stable alias with only prerelease installed resolves nothing",
			setup: func(c *_config.Config) {
				createInstalledVersion(t, c, "1.27rc1")
				os.WriteFile(c.AutoSwitch.ProjectFile, []byte("stable\n"), 0644)
			},
			want:    "",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			// Clean up
			os.Remove(config.AutoSwitch.ProjectFile)
			os.RemoveAll(config.InstallDir)
			os.MkdirAll(config.InstallDir, 0755)

			tt.setup(config)

			got := manager.getLocalVersion()
			if got != tt.want {
				t.Errorf("getLocalVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestManager_CurrentActivationMethod(t *testing.T) {
	tests := []struct {
		name string
		// setup takes the subtest's *testing.T so it can skip or fail against
		// the right test rather than the parent.
		setup   func(*testing.T, *_config.Config)
		want    string
		wantErr bool
	}{
		{
			name: "no active version",
			setup: func(_ *testing.T, c *_config.Config) {
				// Set PATH to non-existent so session check fails
				os.Setenv("PATH", "/nonexistent/path")
			},
			want:    "system-default",
			wantErr: false,
		},
		{
			name: "local version set",
			setup: func(t *testing.T, c *_config.Config) {
				version := "1.20.0"
				createInstalledVersion(t, c, version)
				// Write local version file
				os.WriteFile(c.AutoSwitch.ProjectFile, []byte(version), 0644)
				// Set PATH to include a fake go binary that will return an error, so session check fails
				os.Setenv("PATH", "/nonexistent/path")
			},
			want:    "project-local",
			wantErr: false,
		},
		{
			name: "system default active",
			setup: func(t *testing.T, c *_config.Config) {
				version := "1.20.0"
				versionDir := c.GetVersionDir(version)
				binDir := filepath.Join(versionDir, "bin")
				os.MkdirAll(binDir, 0755)

				// Create go binary
				goPath := filepath.Join(binDir, goExeName())
				os.WriteFile(goPath, []byte("#!/bin/sh\necho 'go version go"+version+" test/test'\n"), 0755)

				// Create symlink; CurrentGlobal reads it under the platform
				// specific name and compares it against bin/go(.exe). Without the
				// link the session branch wins and the assertion below is wrong,
				// so an account that may not create symlinks skips instead.
				if err := os.Symlink(goPath, currentSymlinkPath(c)); err != nil {
					t.Skipf("symlink creation unsupported for this account: %v", err)
				}

				// Temporarily replace PATH to make this version active
				os.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
			},
			want:    "system-default",
			wantErr: false,
		},
		{
			name: "session-only version active",
			setup: func(_ *testing.T, c *_config.Config) {
				version := "1.20.0"
				versionDir := c.GetVersionDir(version)
				binDir := filepath.Join(versionDir, "bin")
				os.MkdirAll(binDir, 0755)

				// Create go binary
				goPath := filepath.Join(binDir, goExeName())
				os.WriteFile(goPath, []byte("#!/bin/sh\necho 'go version go"+version+" test/test'\n"), 0755)

				// Set PATH to include this version but don't create symlink
				os.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
			},
			want:    "session-only",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			originalPath := os.Getenv("PATH")
			defer os.Setenv("PATH", originalPath)
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			// Clean up
			os.RemoveAll(config.InstallDir)
			os.RemoveAll(config.GetBinPath())
			os.Remove(config.AutoSwitch.ProjectFile)
			os.MkdirAll(config.InstallDir, 0755)
			os.MkdirAll(config.GetBinPath(), 0755)

			tt.setup(t, config)

			got := manager.CurrentActivationMethod()
			if got != tt.want {
				t.Errorf("CurrentActivationMethod() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestManager_Info(t *testing.T) {
	tests := []struct {
		name    string
		version string
		setup   func(*_config.Config)
		wantErr bool
	}{
		{
			name:    "version not installed",
			version: "1.20.0",
			setup:   func(c *_config.Config) {},
			wantErr: true,
		},
		{
			name:    "version installed",
			version: "1.20.0",
			setup: func(c *_config.Config) {
				versionDir := c.GetVersionDir("1.20.0")
				binDir := filepath.Join(versionDir, "bin")
				os.MkdirAll(binDir, 0755)
				// Create a mock go binary; validateInstallation looks for
				// bin\go.exe on Windows
				goPath := filepath.Join(binDir, goExeName())
				os.WriteFile(goPath, []byte("#!/bin/sh\necho 'go version go1.20.0 test/test'\n"), 0755)
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			tt.setup(config)

			got, err := manager.Info(tt.version)
			if (err != nil) != tt.wantErr {
				t.Errorf("Info() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr && got == nil {
				t.Error("Expected VersionInfo but got nil")
			}
		})
	}
}

func TestManager_ListRemote(t *testing.T) {
	tests := []struct {
		name       string
		forceCheck bool
		setup      func(*_config.Config)
		wantErr    bool
	}{
		{
			name:       "list remote with invalid API URL",
			forceCheck: false,
			setup: func(c *_config.Config) {
				c.GoReleases.APIURL = "invalid://url"
			},
			wantErr: true,
		},
		{
			name:       "list remote with force check and invalid URL",
			forceCheck: true,
			setup: func(c *_config.Config) {
				c.GoReleases.APIURL = "invalid://url"
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			tt.setup(config)

			_, err := manager.ListRemote(tt.forceCheck)
			if (err != nil) != tt.wantErr {
				t.Errorf("ListRemote() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestManager_ResolveVersion(t *testing.T) {
	_golang.ClearReleasesCache()

	tests := []struct {
		name    string
		input   string
		setup   func(*_config.Config)
		want    string
		wantErr bool
	}{
		{
			name:    "resolve exact version",
			input:   "1.20.0",
			setup:   func(c *_config.Config) {},
			want:    "1.20.0",
			wantErr: false,
		},
		{
			name:  "resolve latest with API failure",
			input: "latest",
			setup: func(c *_config.Config) {
				c.GoReleases.APIURL = "invalid://url"
			},
			want:    "",
			wantErr: true,
		},
		{
			name:  "resolve partial version with API failure",
			input: "1.20",
			setup: func(c *_config.Config) {
				c.GoReleases.APIURL = "invalid://url"
			},
			want:    "",
			wantErr: true,
		},
		{
			name:    "resolve version with no dots",
			input:   "1",
			setup:   func(c *_config.Config) {},
			want:    "",
			wantErr: true,
		},
		{
			name:  "resolve version with one dot that doesn't match",
			input: "99.99",
			setup: func(c *_config.Config) {
				c.GoReleases.APIURL = "invalid://url"
			},
			want:    "",
			wantErr: true,
		},
		{
			name:  "resolve latest with empty versions list",
			input: "latest",
			setup: func(c *_config.Config) {
				c.GoReleases.APIURL = "invalid://url"
			},
			want:    "",
			wantErr: true,
		},
		{
			name:    "resolve version with three dots",
			input:   "1.20.5",
			setup:   func(c *_config.Config) {},
			want:    "1.20.5",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			tt.setup(config)

			got, err := manager.ResolveVersion(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ResolveVersion() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.want && tt.want != "" {
				t.Errorf("ResolveVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestManagerResolveVersionFromReleaseAPI(t *testing.T) {
	_golang.ClearReleasesCache()
	t.Cleanup(_golang.ClearReleasesCache)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		writer.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(writer, `[
            {"version":"go1.27rc1","stable":false,"files":[]},
            {"version":"go1.26.1","stable":true,"files":[]},
            {"version":"go1.25.4","stable":true,"files":[]},
            {"version":"go1","stable":true,"files":[]}
        ]`)
	}))
	defer server.Close()

	config := createTestConfig(t)
	config.GoReleases.APIURL = server.URL
	config.GoReleases.CacheExpiry = 0
	manager := createTestManager(t, config)

	for _, test := range []struct {
		requested string
		want      string
		wantError bool
	}{
		{requested: "latest", want: "1.26.1"},
		{requested: "stable", want: "1.26.1"},
		{requested: "1.25", want: "1.25.4"},
		{requested: "1.27rc1", want: "1.27rc1"},
		{requested: "1.24", wantError: true},
	} {
		got, err := manager.ResolveVersion(test.requested)
		if test.wantError {
			if err == nil {
				t.Fatalf("ResolveVersion(%q)=%q, want error", test.requested, got)
			}
			continue
		}
		if err != nil || got != test.want {
			t.Fatalf("ResolveVersion(%q)=%q err=%v, want %q", test.requested, got, err, test.want)
		}
	}
}

func TestManagerInstallEndToEndWithVerifiedArchive(t *testing.T) {
	var archive bytes.Buffer
	gzipWriter := gzip.NewWriter(&archive)
	tarWriter := tar.NewWriter(gzipWriter)
	goName := "go/bin/go"
	if runtime.GOOS == "windows" {
		goName += ".exe"
	}
	entries := []struct {
		name string
		data string
	}{
		{name: goName, data: "#!/bin/sh\necho 'go version go1.30.1 test/test'\n"},
		{name: "go/bin/gofmt", data: "#!/bin/sh\nexit 0\n"},
	}
	for _, entry := range entries {
		header := &tar.Header{Name: entry.name, Mode: 0755, Size: int64(len(entry.data)), Typeflag: tar.TypeReg}
		if err := tarWriter.WriteHeader(header); err != nil {
			t.Fatal(err)
		}
		if _, err := tarWriter.Write([]byte(entry.data)); err != nil {
			t.Fatal(err)
		}
	}
	if err := tarWriter.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gzipWriter.Close(); err != nil {
		t.Fatal(err)
	}
	archiveBytes := archive.Bytes()
	checksum := fmt.Sprintf("%x", sha256.Sum256(archiveBytes))
	filename := fmt.Sprintf("go1.30.1.%s-%s.tar.gz", runtime.GOOS, runtime.GOARCH)

	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/api":
			writer.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(writer, `[{"version":"go1.30.1","stable":true,"files":[{"filename":%q,"os":%q,"arch":%q,"version":"go1.30.1","sha256":%q,"size":%d,"kind":"archive"}]}]`, filename, runtime.GOOS, runtime.GOARCH, checksum, len(archiveBytes))
		case "/" + filename:
			writer.Header().Set("Content-Length", fmt.Sprintf("%d", len(archiveBytes)))
			_, _ = writer.Write(archiveBytes)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	_golang.ClearReleasesCache()
	t.Cleanup(_golang.ClearReleasesCache)
	config := createTestConfig(t)
	config.GoReleases.APIURL = server.URL + "/api"
	config.GoReleases.DownloadURL = server.URL + "/%s"
	config.GoReleases.CacheExpiry = 0
	config.Download.RetryCount = 1
	manager := createTestManager(t, config)

	if err := manager.Install("1.30.1"); err != nil {
		t.Fatalf("Install() error=%v", err)
	}
	if !manager.IsInstalled("1.30.1") {
		t.Fatal("committed installation is not valid")
	}
	info, err := manager.Info("1.30.1")
	if err != nil || info.InstallDate.IsZero() {
		t.Fatalf("installed metadata info=%v err=%v", info, err)
	}
	if err := manager.Install("1.30.1"); err == nil || !strings.Contains(err.Error(), "already installed") {
		t.Fatalf("duplicate Install() error=%v", err)
	}
}

func TestManager_createSymlink(t *testing.T) {
	tests := []struct {
		name    string
		version string
		setup   func(*_config.Config)
		wantErr bool
	}{
		{
			name:    "create symlink successfully",
			version: "1.20.0",
			setup: func(c *_config.Config) {
				createInstalledVersion(t, c, "1.20.0")
			},
			wantErr: false,
		},
		{
			name:    "create symlink with bin directory creation failure",
			version: "1.20.0",
			setup: func(c *_config.Config) {
				createInstalledVersion(t, c, "1.20.0")

				// Put a regular file where the bin directory belongs so
				// os.MkdirAll fails with ENOTDIR on every platform. A read-only
				// parent directory would not stop mkdir on Windows.
				os.RemoveAll(c.GetBinPath())
				os.WriteFile(c.GetBinPath(), []byte("not a directory"), 0644)
			},
			wantErr: true,
		},
		{
			name:    "create symlink with symlink creation failure",
			version: "1.20.0",
			setup: func(c *_config.Config) {
				versionDir := c.GetVersionDir("1.20.0")
				os.MkdirAll(filepath.Join(versionDir, "bin"), 0755)

				// Make bin directory read-only
				os.Chmod(c.GetBinPath(), 0444)
			},
			wantErr: true,
		},
		{
			name:    "create symlink with non-empty directory at symlink location",
			version: "1.20.0",
			setup: func(c *_config.Config) {
				versionDir := c.GetVersionDir("1.20.0")
				os.MkdirAll(filepath.Join(versionDir, "bin"), 0755)

				// Create a non-empty directory at the symlink location
				symlinkPath := c.GetCurrentSymlink()
				os.MkdirAll(symlinkPath, 0755)
				// Add a file inside to make removal fail (non-empty dir)
				os.WriteFile(filepath.Join(symlinkPath, "file.txt"), []byte("data"), 0644)
			},
			wantErr: true,
		},
		{
			name:    "replace existing symlink",
			version: "1.20.0",
			setup: func(c *_config.Config) {
				// Create old symlink
				oldVersion := "1.19.0"
				oldVersionDir := c.GetVersionDir(oldVersion)
				os.MkdirAll(filepath.Join(oldVersionDir, "bin"), 0755)
				symlinkPath := c.GetCurrentSymlink()
				oldTargetPath := filepath.Join(oldVersionDir, "bin", "go")
				os.Symlink(oldTargetPath, symlinkPath)

				// Create new version
				createInstalledVersion(t, c, "1.20.0")
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			// Clean up
			os.RemoveAll(config.GetBinPath())
			os.MkdirAll(config.GetBinPath(), 0755)

			tt.setup(config)

			// Cleanup permissions after test
			t.Cleanup(func() {
				parentDir := filepath.Dir(config.GetBinPath())
				os.Chmod(parentDir, 0755)
				os.Chmod(config.GetBinPath(), 0755)
				os.RemoveAll(config.GetCurrentSymlink())
			})

			err := manager.createSymlink(tt.version)
			if (err != nil) != tt.wantErr {
				t.Errorf("createSymlink() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestManager_getCurrentSessionVersion(t *testing.T) {
	tests := []struct {
		name    string
		setup   func(*_config.Config)
		want    string
		wantErr bool
	}{
		{
			name: "get current session version successfully",
			setup: func(c *_config.Config) {
				createInstalledVersion(t, c, "1.21.0")
				binDir := filepath.Join(c.GetVersionDir("1.21.0"), "bin")
				originalPath := os.Getenv("PATH")
				os.Setenv("PATH", binDir+string(os.PathListSeparator)+originalPath)
			},
			want:    "1.21.0",
			wantErr: false,
		},
		{
			name: "get current session version with error",
			setup: func(c *_config.Config) {
				// Set PATH to a non-existent directory
				os.Setenv("PATH", "/nonexistent/path")
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "get current session version with invalid output format",
			setup: func(c *_config.Config) {
				// Create a fake go binary outside the managed install root. The
				// platform suffix is required or exec.LookPath ignores it on Windows.
				binDir := filepath.Join(c.GetBinPath(), "fakego")
				os.MkdirAll(binDir, 0755)
				goPath := filepath.Join(binDir, goExeName())
				os.WriteFile(goPath, []byte("#!/bin/sh\necho 'invalid output'\n"), 0755)
				os.Chmod(goPath, 0755)
				originalPath := os.Getenv("PATH")
				os.Setenv("PATH", binDir+string(os.PathListSeparator)+originalPath)
			},
			want:    "",
			wantErr: true,
		},
		{
			name: "get current session version with empty version string",
			setup: func(c *_config.Config) {
				// Create a fake go binary outside the managed install root that
				// reports no version, again with the platform specific name.
				binDir := filepath.Join(c.GetBinPath(), "fakego")
				os.MkdirAll(binDir, 0755)
				goPath := filepath.Join(binDir, goExeName())
				os.WriteFile(goPath, []byte("#!/bin/sh\necho 'go version  test/test'\n"), 0755)
				os.Chmod(goPath, 0755)
				originalPath := os.Getenv("PATH")
				os.Setenv("PATH", binDir+string(os.PathListSeparator)+originalPath)
			},
			want:    "",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := createTestConfig(t)
			manager := createTestManager(t, config)

			// Save original PATH
			originalPath := os.Getenv("PATH")
			t.Cleanup(func() {
				os.Setenv("PATH", originalPath)
			})

			tt.setup(config)

			got, err := manager.getCurrentSessionVersion()
			if (err != nil) != tt.wantErr {
				t.Errorf("getCurrentSessionVersion() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if got != tt.want {
				t.Errorf("getCurrentSessionVersion() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestManagerRejectsUnsafeVersionPaths(t *testing.T) {
	config := createTestConfig(t)
	manager := createTestManager(t, config)

	sentinelDir := filepath.Join(filepath.Dir(config.InstallDir), "sentinel")
	if err := os.MkdirAll(sentinelDir, 0755); err != nil {
		t.Fatal(err)
	}
	sentinelFile := filepath.Join(sentinelDir, "keep.txt")
	if err := os.WriteFile(sentinelFile, []byte("keep"), 0644); err != nil {
		t.Fatal(err)
	}

	unsafeVersions := []string{
		"../sentinel",
		"x/../../sentinel",
		"/tmp/sentinel",
		`//server/share`,
		`\\server\share`,
		`C:\sentinel`,
		`..\sentinel`,
		"",
		" ",
		"\t",
		"1",
		"%2e%2e/sentinel",
		"1.25.1/../../sentinel",
	}

	for _, version := range unsafeVersions {
		t.Run(version, func(t *testing.T) {
			if manager.IsInstalled(version) {
				t.Fatalf("unsafe version %q must not be considered installed", version)
			}
			if err := manager.Uninstall(version); err == nil {
				t.Fatalf("Uninstall(%q) succeeded, want validation error", version)
			}
			if err := manager.Use(version, false, false); err == nil {
				t.Fatalf("Use(%q) succeeded, want validation error", version)
			}
			if _, err := manager.Info(version); err == nil {
				t.Fatalf("Info(%q) succeeded, want validation error", version)
			}
		})
	}

	if data, err := os.ReadFile(sentinelFile); err != nil || string(data) != "keep" {
		t.Fatalf("sentinel outside install root was modified: data=%q err=%v", data, err)
	}
}

func TestManagerRejectsIncompleteInstallation(t *testing.T) {
	config := createTestConfig(t)
	manager := createTestManager(t, config)
	version := "1.25.1"

	if err := os.MkdirAll(config.GetVersionDir(version), 0755); err != nil {
		t.Fatal(err)
	}
	if manager.IsInstalled(version) {
		t.Fatal("directory without bin/go must not be considered installed")
	}
	versions, err := manager.ListInstalled()
	if err != nil {
		t.Fatal(err)
	}
	if len(versions) != 0 {
		t.Fatalf("incomplete installation appeared in installed list: %v", versions)
	}
	if err := manager.Use(version, false, false); err == nil {
		t.Fatal("incomplete installation was activated")
	}
}

func TestManagerDefaultActivationLinksFullToolchain(t *testing.T) {
	config := createTestConfig(t)
	manager := createTestManager(t, config)
	for _, version := range []string{"1.24.1", "1.25.2"} {
		createInstalledVersion(t, config, version)
	}

	if err := manager.Use("1.24.1", true, false); err != nil {
		t.Fatal(err)
	}
	if err := manager.Use("1.25.2", true, false); err != nil {
		t.Fatal(err)
	}
	for _, executable := range []string{"go", "gofmt"} {
		if runtime.GOOS == "windows" {
			executable += ".exe"
		}
		linkPath := filepath.Join(config.GetBinPath(), executable)
		target, err := os.Readlink(linkPath)
		if err != nil {
			t.Fatalf("%s is not an activated toolchain link: %v", executable, err)
		}
		expected := filepath.Join(config.GetVersionDir("1.25.2"), "bin", executable)
		if filepath.Clean(target) != filepath.Clean(expected) {
			t.Fatalf("%s target = %s, want %s", executable, target, expected)
		}
	}
	if config.DefaultVersion != "1.25.2" {
		t.Fatalf("default version = %s, want 1.25.2", config.DefaultVersion)
	}
}

func TestManagerDefaultActivationRollsBackOnShellFailure(t *testing.T) {
	config := createTestConfig(t)
	manager := createTestManager(t, config)
	createInstalledVersion(t, config, "1.24.1")
	createInstalledVersion(t, config, "1.25.2")
	config.DefaultVersion = "1.24.1"
	if err := config.Save(); err != nil {
		t.Fatal(err)
	}
	if err := manager.createSymlink("1.24.1"); err != nil {
		t.Fatal(err)
	}
	manager.shell.(*mockShell).executeErr = fmt.Errorf("injected shell failure")

	if err := manager.Use("1.25.2", true, false); err == nil {
		t.Fatal("default activation succeeded despite shell failure")
	}
	if config.DefaultVersion != "1.24.1" {
		t.Fatalf("default version was not restored: %s", config.DefaultVersion)
	}
	for _, executable := range []string{"go", "gofmt"} {
		if runtime.GOOS == "windows" {
			executable += ".exe"
		}
		target, err := os.Readlink(filepath.Join(config.GetBinPath(), executable))
		if err != nil || !strings.Contains(target, "go1.24.1") {
			t.Fatalf("%s link was not restored: target=%s err=%v", executable, target, err)
		}
	}
}

func TestManagerLocalActivationRollsBackOnShellFailure(t *testing.T) {
	config := createTestConfig(t)
	manager := createTestManager(t, config)
	createInstalledVersion(t, config, "1.25.2")
	if err := os.WriteFile(config.AutoSwitch.ProjectFile, []byte("1.24.1\n"), 0600); err != nil {
		t.Fatal(err)
	}
	manager.shell.(*mockShell).executeErr = fmt.Errorf("injected shell failure")

	if err := manager.Use("1.25.2", false, true); err == nil {
		t.Fatal("local activation succeeded despite shell failure")
	}
	data, err := os.ReadFile(config.AutoSwitch.ProjectFile)
	if err != nil || string(data) != "1.24.1\n" {
		t.Fatalf("local file was not restored: data=%q err=%v", data, err)
	}
	// Windows only reports 0444 or 0666 from os.Stat (FILE_ATTRIBUTE_READONLY),
	// so 0600 is unreachable there.
	if runtime.GOOS != "windows" {
		info, err := os.Stat(config.AutoSwitch.ProjectFile)
		if err != nil {
			t.Fatalf("failed to stat restored local file: %v", err)
		}
		if info.Mode().Perm() != 0600 {
			t.Fatalf("local file mode was not preserved: mode=%v", info.Mode().Perm())
		}
	}
}

func TestManagerDefaultActivationProtectsRegularFiles(t *testing.T) {
	config := createTestConfig(t)
	manager := createTestManager(t, config)
	createInstalledVersion(t, config, "1.25.2")
	gofmtName := "gofmt"
	if runtime.GOOS == "windows" {
		gofmtName += ".exe"
	}
	protectedPath := filepath.Join(config.GetBinPath(), gofmtName)
	if err := os.WriteFile(protectedPath, []byte("user file"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := manager.Use("1.25.2", true, false); err == nil {
		t.Fatal("default activation replaced a regular file")
	}
	data, err := os.ReadFile(protectedPath)
	if err != nil || string(data) != "user file" {
		t.Fatalf("regular file was modified: data=%q err=%v", data, err)
	}
	if config.DefaultVersion != "" {
		t.Fatalf("default changed despite link collision: %s", config.DefaultVersion)
	}
}
