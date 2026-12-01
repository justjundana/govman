# Release Notes

This document contains the release history and changes for govman.

## Version Format

govman follows Semantic Versioning (SemVer):
- MAJOR.MINOR.PATCH (e.g., 1.2.3)
- MAJOR: Breaking changes
- MINOR: New features (backwards compatible)
- PATCH: Bug fixes (backwards compatible)

## Latest Release

### v1.3.6

**Release Date:** December 1, 2026

v1.3.6 is a bug-fix and shell-integration patch focused on release lookup robustness, version resolution, and generated shell integrations.

**Release Lookup and Version Resolution:**
- Remote release lookups skip unsupported legacy entries such as `go1`; an all-invalid response still reports an error.
- Active-version detection only accepts a final `go<version>/bin/go` (or `.exe`) component, so parent directories such as `go1.2-cache` cannot be mistaken for the managed toolchain.
- Prerelease pins such as `1.27rc1` are exact versions and are no longer treated as partial `major.minor` requests.
- Project-local aliases (`latest`, `stable`) and partial `major.minor` values resolve against installed versions consistently for auto-switch, `refresh`, `prune`, and uninstall protection.
- `latest` and `stable` resolve only to stable installed versions. If only prereleases are installed, CLI commands report an error and project-local resolution finds no match instead of selecting a prerelease.
- `govman info default` and `govman uninstall default` resolve the configured default version. Uninstall also refuses the configured default when its activation symlink is missing.

**Shell Integration:**
- Fish `govman use` now keeps activation session-scoped (`fish_add_path -g -P`) and moves an already-present toolchain directory to the front (`-m`), so stale Go version paths cannot shadow the selected one. The explicit `-g` is required on Fish 3.2.0, where `-P` alone only changed a function-local `PATH`.
- The Fish startup block also moves `~/.govman/bin` to the front without writing version directories into universal `fish_user_paths`.
- Existing Fish integrations must be regenerated with `govman init --force --shell fish` and Fish restarted. Fish 3.2 or newer is required for `fish_add_path -g -P -p -m`.
- The generated PowerShell profile now escapes `${projectFile}:`. The previous `$projectFile:` form was parsed as a drive-qualified variable and prevented the entire profile from loading. Existing PowerShell integrations must be regenerated with `govman init --force --shell powershell` and reloaded with `. $PROFILE`.
- `govman use` and `govman refresh` suppress the informational eval hint when output is captured by the generated shell wrapper. Direct terminal invocation still shows the hint as a fallback.
- Generated Bash, Zsh, Fish, and PowerShell auto-switch functions now preserve and compare `rc`, `beta`, and `alpha` suffixes exactly. A matching prerelease pin no longer causes a redundant switch, and a partial `major.minor` requirement switches away from an active prerelease instead of treating it as stable. Existing integrations must be regenerated with `govman init --force --shell <shell>`.
- Generated Bash and Zsh auto-switch hooks normalize Git Bash/MSYS paths before comparing the active toolchain. On Windows, `command -v go` returns `/c/...` while the install root may be stored as `C:\...`, so the hook previously treated the active version as unknown and ran a redundant `govman use`. Regenerate existing integrations with `govman init --force --shell <shell>`.
- Bash, Zsh, and Fish PATH escaping preserves `!` and `'` instead of inserting a literal backslash, so installation paths containing those characters produce valid shell commands.

**Downloads and Installation:**
- Abandoned download cache locks are reclaimed through a heartbeat mechanism instead of blocking later downloads until the process timeout expires.
- The PowerShell installer creates the Command Prompt `govman.cmd` wrapper before configuring PowerShell integration.
- The installer validates an existing binary with `--version`. Stale profile markers and invalid binaries are repaired by a normal install instead of cancelling, while a working installation remains a successful no-op.

**Security and Builds:**
- Release, container, and analysis builds use Go 1.26.x instead of the end-of-life Go 1.25 line. The container base is `golang:1.26.11-alpine3.24`, which includes the `net/http` fix for GO-2026-6859. The module still builds with Go 1.25 for compatibility.
- Updated `golang.org/x/text` to v0.41.0 to address GO-2026-6629 in `x/text/secure/precis`.

### v1.3.5

**Release Date:** September 1, 2026

v1.3.5 is a compatibility patch that lets govman read configuration files written by pre-v1.3.4 releases.

**Bug Fixes:**
- Legacy config keys without underscores (`maxconnections`, `retrycount`, `retrydelay`, `projectfile`, `autodetect`, `apiurl`, `downloadurl`, `cacheexpiry`, `githubapiurl`, `githubreleasesurl`) are migrated automatically on load to their current snake_case names.
- Upgrading no longer fails with "invalid keys" errors when the existing config still uses the old key names.
- The original config is preserved as `config.yaml.migrated.bak` (mode `0600`) before it is rewritten; configs that already use current key names are left untouched.

**Compatibility:**
- Existing commands, flags, config files, installed version directories, `.govman-goversion` files, and shell blocks remain supported.
- No manual configuration editing is required when upgrading from any earlier release.

### v1.3.4

**Release Date:** August 1, 2026

v1.3.4 is a security, integrity, and reliability patch. It adds no command, flag, config key, or product feature.

**Security:**
- Version input is validated before any filesystem mutation, and managed paths are contained under the configured installation root.
- Go archives are extracted into an isolated sibling staging directory with path, type, mode, file-count, per-file-size, and total-size checks.
- Standalone installers and `govman selfupdate` require an exact SHA-256 entry from `checksums.txt` before executing or replacing a binary.
- Unix shell config removal requires one complete exact marker block. Windows PATH updates compare normalized entries instead of performing substring replacement.

**Bug Fixes:**
- Partial installations are no longer reported as installed.
- Default activation exposes the complete selected toolchain, including `go` and `gofmt`.
- Default and local activation roll back when persistence, links, or PATH output fail.
- Full versions are exact pins; only `major.minor` input floats to the highest installed patch.
- Download resume validates `206 Content-Range`, length, and total size; transient HTTP failures use bounded retry behavior.
- Shell wrappers invoke govman once, generated comparisons handle partial versions, and leaving a project restores the default version.
- Windows self-update completes through a detached helper after the running executable exits.
- Docker images use the correct health command and target architecture.

**Reliability and Release Engineering:**
- Configuration decoding is isolated, strict, validated, permission-restricted, and transactional.
- Install completion metadata records an accurate UTC timestamp.
- CI covers supported Go versions and platforms, race detection, static/security analysis, scripts, Docker, coverage, and release snapshots.
- GoReleaser emits seven exact raw binaries and one checksum manifest. A failed target prevents publication.
- Coverage gates require at least 80% total statements and 70% for `internal/cli`.

**Compatibility:**
- Existing commands, flags, config files, installed version directories, `.govman-goversion` files, and shell blocks remain supported.
- `download.parallel`, `download.max_connections`, `mirror.*`, `shell.auto_detect`, and `shell.completion` remain accepted for config compatibility but are reserved/no-op in v1.3.4.
- No `GOVMAN_HOME` behavior is provided. Configure `install_dir`, `cache_dir`, or `--config` explicitly.

## Previous Releases

### v1.3.4

**Release Date:** August 01, 2026

**Highlights:**
- 🔒 **Security:** Strict version input validation and contained paths, transactional archive extraction, SHA-256 verification for installers and self-update, and hardened shell/PATH cleanup
- 🛠️ **Reliability:** Isolated Viper state with strict decoding, transactional temp files, deterministic builds, and install metadata

### v1.3.3

**Release Date:** June 01, 2026

**Highlights:**
- 🐛 **Fix:** Replaced broken interactive progress bar with clean log-style output (no more garbling on terminal resize)
- 🧹 **Code Quality:** Reduced cyclomatic complexity across all flagged functions to achieve 100% on Go Report Card's gocyclo check
- 🧹 **Code Quality:** Fixed ineffectual assignment in `listRemoteVersions` to achieve 100% on Go Report Card's ineffassign check

**Progress Bar:**
- Replaced interactive single-line progress bar (`\r` + ANSI) with log-style percentage output
  - Previous implementation garbled on terminal resize in macOS Terminal.app
  - New output prints one clean line per progress update, throttled to 1 per second
  - Each line shows: percentage, downloaded/total size, speed, and ETA
  - Skips duplicate percentage lines to keep output concise
  - Removed `golang.org/x/term` dependency (no longer needed)
  - Zero risk of terminal garbling — uses plain `fmt.Printf` with newlines

**Code Quality:**
- Reduced cyclomatic complexity in `newPruneCmd` by extracting `getProtectedVersions`, `executePrune`, and `reportPruneResults` helpers
- Reduced cyclomatic complexity in `newUseCmd` by extracting `resolveAlias`, `resolvePartialVersion`, `resolveFullVersion`, and `resolveVersionForUse` helpers
- Reduced cyclomatic complexity in `listRemoteVersions` by extracting `countVersionStats` and `formatVersionTypeDesc` helpers
- Fixed ineffectual assignment to `versionTypeDesc` in `listRemoteVersions`
- Reduced cyclomatic complexity in `newInstallCmd` and `newUninstallCmd` by extracting `installVersions` and `uninstallVersions` helpers
- Reduced cyclomatic complexity in `runSelfUpdate` by extracting `findAssetURL`, `downloadBinary`, `replaceBinary`, and `cleanupBackupFiles` helpers
- Reduced cyclomatic complexity in `downloadFile` by extracting `downloadWithRetry`, `handleResumeResponse`, and `setupProgressReader` helpers
- Reduced cyclomatic complexity in `extractTarGz` and `extractZip` by extracting `validateArchivePath`, `ensureParentDir`, `extractTarEntry`, and `extractZipFile` helpers

**Test Improvements:**
- Split `TestGlobalLogger` into `TestGlobalLogger` and `TestGlobalLoggerExtended`
- Extracted `createTestTarGz` and `verifyExtractedFile` helpers from `TestDownloader_extractTarGz`
- Extracted `testInitializeUnixShell`, `testInitializePowerShell`, and `testInitializeCmdShell` helpers from `TestInitializeShellWithExistingConfig`
- Split `TestReleaseAndFileStructs` into `TestReleaseJSONUnmarshaling`, `TestFileJSONUnmarshaling`, and `TestVersionInfoStructFields`
- Extracted `setTestHome` and `makeGovmanDirReadOnly` helpers from `TestLoad`

---

### v1.3.2

**Release Date:** May 01, 2026

**Highlights:**
- 🐛 Fixed `install` wildcard with `--unstable` stripping stable versions
- 🐛 Fixed selfupdate cross-device rename failure on Linux
- 🐛 Fixed selfupdate asset matching using substring instead of exact name
- 🐛 Fixed symlink replacement not being fully atomic
- 🐛 Fixed shell auto-switch triggering redundant switches with partial versions
- 🐛 Fixed `use` command allowing `--default` and `--local` simultaneously
- 🐛 Fixed progress bar not clamping negative values
- 🐛 Fixed `list --remote --beta` not counting alpha versions as unstable
- 🧹 Added missing `cmd` shell support in `init --shell` flag
- 🧹 Cleaned up unnecessary arguments in error logging calls

**Bug Fixes:**
- Fixed `install` wildcard expansion with `--unstable` flag stripping stable versions
  - `govman install '1.14.*' --unstable` previously returned only prerelease versions
  - Now correctly returns both stable and prerelease versions matching the pattern
- Fixed selfupdate cross-device rename failure on Linux
  - Temp file was created in system temp dir (`/tmp`), causing `EXDEV` error when renaming to binary dir on a different filesystem
  - Now creates temp file in the same directory as the current binary
- Fixed selfupdate asset matching using substring instead of exact name
  - `strings.Contains` could match `govman-linux-amd64-v2` when looking for `govman-linux-amd64`
  - Now uses exact name comparison
- Fixed symlink replacement not being fully atomic
  - `manager.createSymlink` removed the old symlink before calling `symlink.Create`, creating a gap where no symlink existed
  - Removed redundant `os.Remove` since `symlink.Create` already performs atomic replacement via temp-symlink + `os.Rename`
- Fixed shell auto-switch hooks triggering redundant version switches with partial versions
  - `.govman-goversion` with `1.25` and active version `1.25.3` would trigger an unnecessary switch because `"1.25.3" != "1.25"`
  - Auto-switch hooks in all 4 shells (Bash, Zsh, Fish, PowerShell) now truncate the current version to match the format of the required version before comparison
- Fixed `use` command allowing `--default` and `--local` flags simultaneously
  - These flags are mutually exclusive but were not validated
  - Now enforced via Cobra's `MarkFlagsMutuallyExclusive`
- Fixed progress bar `Set()` method not clamping negative values
  - Negative values are now clamped to `0`
- Fixed `list --remote --beta` not counting alpha versions as unstable in summary output
- Added missing `cmd` shell support in `init --shell` flag
  - `govman init --shell cmd` was not recognized despite `CmdShell` being fully implemented
- Cleaned up unnecessary trailing empty string arguments in `ErrorWithHelp` calls across CLI commands

---

### v1.3.1

**Release Date:** April 01, 2026

**Highlights:**
- 🐛 **Critical:** Fixed `refresh` command failing with aliases and partial versions
- 🐛 **Critical:** Fixed selfupdate binary download not validating HTTP status code
- 🐛 **Critical:** Fixed download resume producing corrupted archives
- 🐛 Fixed selfupdate version comparison using string equality instead of SemVer
- 🐛 Fixed `prune` using overly broad version matching for local version protection
- 🐛 Fixed misleading indentation in Bash/Zsh/Fish auto-switch hooks
- 🐛 Fixed `.govman-goversion` file missing trailing newline
- ⚡ Moved HTTP request outside write lock in releases cache
- 🧹 `list --remote` now defaults to stable versions (consistent with `install`)

**Bug Fixes:**
- **Critical:** Fixed `refresh` command failing with aliases (`latest`/`stable`) and partial versions (`1.25`)
  - Now resolves aliases via `ResolveVersion()` and partial versions via `FindBestMatchingVersion()`
  - Consistent with `use`, `info`, and `install` commands
- **Critical:** Fixed selfupdate binary download not validating HTTP status code
  - A 404 or error response would silently corrupt the binary
  - Now validates status code before writing response body to temp file
- **Critical:** Fixed download resume producing corrupted archives
  - When a `Range` header was sent but server responded with `200 OK` instead of `206 Partial Content`, the full file was appended to the existing partial file
  - Now truncates the file and restarts download from scratch when server does not support resume
- Fixed selfupdate version comparison using string equality instead of SemVer
  - `v1.3.0` vs `1.3.0` would incorrectly report updates available
  - Now uses `CompareVersions` with prefix normalization for reliable comparison
- Fixed `prune` command using overly broad `strings.HasPrefix` for local version protection
  - Version `1.2` in `.govman-goversion` would incorrectly protect `1.20.x`, `1.21.x`, etc.
  - Now uses `FindBestMatchingVersion` for precise major.minor matching
- Fixed misleading indentation in auto-switch hooks for Bash, Zsh, and Fish shells
  - Go version check and switch logic blocks appeared to be inside a non-existent block
  - Corrected indentation to properly align with the parent `if` block
- Fixed `.govman-goversion` file not ending with trailing newline
  - `setLocalVersion` now writes version with `\n` suffix per text file conventions
- Removed duplicate "Updated Makefile" entry from v1.3.0 CHANGELOG

**Performance:**
- Moved HTTP request outside write lock in releases cache (`fetchReleasesWithConfig`)
  - Previously blocked all goroutines for up to 30 seconds during slow network requests
  - Now releases write lock before making HTTP call and re-acquires only to update cache

**Changes:**
- `list --remote` now defaults to showing only stable versions, consistent with `install` behavior
  - Removed redundant `--stable-only` flag since stable is now the default
  - Use `--beta` flag to include pre-release versions
- Corrected `install` command's `--unstable` flag description from "Show only" to "Include unstable versions"

---

### v1.3.0

**Release Date:** March 01, 2026

**Highlights:**
- 🚀 **New:** `prune` command to remove unused Go versions
- ⚡ **Performance:** Optimized auto-switch hook to skip unnecessary `go version` calls
- ⚡ **Performance:** Replaced `filepath.Walk` with `filepath.WalkDir` for faster directory size calculation
- 🧹 **Refactor:** Deduplicated `versionFormatRegex` across CLI and manager packages
- 🛡️ Hardened `.govman-goversion` parsers for edge cases across all shells
- 🐛 Fixed backup cleanup issues on Windows selfupdate
- 🐛 Added `stable` alias support to `ResolveVersion`
- 🐛 **Critical:** Fixed `govman refresh` not actually switching Go version
- 🛠️ **Refactor:** Updated `Makefile` to use dynamic `$(HOME)` path for local installation

**Features:**
- New `prune` command to remove unused Go versions
  - Automatically identifies Go versions that are no longer referenced by any project
  - Removes stale installations to free up disk space
  - Provides summary of freed disk space after cleanup

**Performance:**
- Optimized auto-switch shell hook to skip `go version` call when unnecessary
  - Reduces overhead on shell startup and directory changes
  - Hook now only invokes `go version` when a version switch is actually needed
- Replaced `filepath.Walk` with `filepath.WalkDir` in `getDirSize`
  - `WalkDir` avoids unnecessary `os.Stat` calls on each directory entry
  - Improves `govman info <version>` response time for large installations

**Refactoring:**
- Deduplicated `versionFormatRegex` across `cli/refresh.go` and `manager/manager.go`
  - Exported as `VersionFormatRegex` from manager package for reuse
  - Removed duplicate definition and unused `regexp` import
- Updated `Makefile` to use dynamic `$(HOME)` path instead of hardcoded static path for `install-local` target

**Bug Fixes:**
- Hardened `.govman-goversion` parsers for edge cases across all shells
  - Improved robustness when handling malformed or unexpected file content
  - Better handling of whitespace, empty lines, and special characters
- Gracefully handle backup cleanup on Windows with startup routine in selfupdate
  - Resolves issues where locked backup files could not be removed immediately after update
  - Adds a deferred cleanup mechanism via a startup routine
- Added `stable` alias support to `Manager.ResolveVersion`
  - `govman install stable` now correctly resolves to the latest stable version
  - Previously, `stable` was accepted by the regex validator but silently passed through unresolved
- **Critical:** Fixed `govman refresh` not actually switching Go version
  - Shell wrapper function only intercepted `govman use`, not `govman refresh`
  - `refresh` output was printed to stdout but never eval'd in the current shell
  - Added `refresh` to wrapper intercept in all shells: Bash, Zsh, Fish, PowerShell

---

### v1.2.0

**Release Date:** February 01, 2026

**Highlights:**
- 🎯 **New:** Wildcard pattern support for batch install/uninstall operations
- 📦 Install or uninstall multiple versions matching a pattern (e.g., `1.14.*`)
- ✅ Confirmation prompt for batch operations with `-y` flag to skip

**Features:**
- Wildcard pattern support for `install` and `uninstall` commands
  - `govman install '1.14.*'` - Install all stable versions matching the pattern
  - `govman uninstall '1.14.*'` - Uninstall all installed versions matching the pattern
  - Shows list of matching versions and asks for confirmation before proceeding
  - Use `-y` or `--yes` flag to skip confirmation: `govman install '1.14.*' -y`
  - **Important:** Quote the pattern (`'1.14.*'`) to prevent shell glob expansion!
- `--unstable` flag for `install` command
  - Include beta/rc versions when using wildcard patterns
  - Example: `govman install '1.22.*' --unstable` includes `1.22rc1`, `1.22beta1`, etc.

---

### v1.1.1

**Release Date:** January 01, 2026

**Highlights:**
- 🐛 **Critical:** Fixed version alias resolution bug affecting `use`, `info`, and `uninstall` commands
- 🐛 **Critical:** Added HTTP status validation for GitHub API in selfupdate
- 🔒 Added version format validation for enhanced security
- 🏎️ Performance and code quality improvements from comprehensive code audit

**Bug Fixes:**
- **Critical:** Fixed version alias resolution bug in `use`, `info`, and `uninstall` commands
  - `govman use latest` would fail after `govman install latest` with "version latest not installed"
  - All commands now resolve aliases and partial versions to actual installed versions before processing
- **Critical:** Added HTTP status code validation in `getLatestRelease` (selfupdate.go)
  - Previously, 404/500 responses caused confusing JSON parsing errors
  - Now provides clear error: "GitHub API returned status 404: Not Found"
- Simplified redundant prerelease logic in selfupdate
- Fixed download cache - archives no longer deleted after extraction (use `govman clean` to manage cache)
- Added atomic config writes to prevent corruption on crash
- Added percentage/width clamping in progress bar for edge cases
- Clean up backup files after successful selfupdate (removes `.bak.*` accumulation)
- Improved symlink version extraction using regex (more robust across platforms)
- Fixed tar extraction not handling symlinks (validates targets for security)
- Implemented atomic symlink creation to eliminate TOCTOU race condition
- Added version format validation in `refresh` command for `.govman-goversion` files
- Improved selfupdate temp file cleanup (checks existence before removal after rename)

**Internal Changes:**
- Removed redundant `min` function (Go 1.21+ built-in)
- Simplified config loading by removing unnecessary mutex
- Added shared HTTP client for selfupdate operations (connection reuse)
- Eliminated TOCTOU race condition in releases cache with double-checked locking
- Improved error logging throughout CLI commands
- Extracted `configMarkers` slices to package-level constant for maintainability
- Removed unused `shell` parameter from `initializeCmdShell` function
- Added package documentation for `progress` package
- Extracted update throttle interval to named constant `updateThreshold`

---

### v1.1.0

**Release Date:** December 01, 2025

**Highlights:**
- 🎉 Version aliases support for `use` command
- 🗑️ Multi-version uninstall support
- 🎯 Flexible version matching for `.govman-goversion` files
- 🔒 Critical security fixes for shell integration
- 🛡️ Enhanced stability and robustness improvements
- 🧹 Internal code cleanup and refactoring

**Features:**
- `use` command now supports version aliases (e.g., `latest`, `1.25`)
- `uninstall` command now supports multiple versions in a single command
  - Batch uninstallation with progress tracking for each version (`[1/4]`, `[2/4]`, etc.)
  - Displays total disk space freed across all uninstalled versions
  - Continues processing remaining versions if one fails
  - Example: `govman uninstall 1.24.1 1.24.2 1.24.3`
  - Comprehensive summary output showing successes and failures
  - Matches the behavior of the `install` command for consistency
- Improved pattern matching and display for `list --remote` command
- Flexible version matching for `.govman-goversion` files
  - `.govman-goversion` can now contain partial versions (e.g., `1.25`) that match any installed version with the same major.minor
  - Automatically selects the highest available patch version when multiple matches exist
  - Example: `1.25` in `.govman-goversion` will match `1.25.1`, `1.25.4`, or `1.25.9` (picks highest)
  - Backward compatible with exact version specifications
  - Improves developer experience by removing strict version requirements

**Internal Changes:**
- Renamed `.govman-version` to `.govman-goversion` for clarity and improved specificity in tracking Go versions.
- Removed `IsValidVersion` from `golang` package
- Removed `Step` logging functionality from `logger` package
- Removed `GetDefaultVersionFromSymlink` from `manager` package
- Removed `MultiProgress` from `progress` package as it was unused
- Removed `DetectAll` from `shell` package
- Removed custom `ReadLink` from `symlink` package
- Refactored tests to be more robust and less dependent on removed code
- Only internal/unused code was removed; no breaking changes

**Bug Fixes:**
- **Critical:** Fixed CmdShell using wrong escaping function (`escapeBashPath` → `escapeCmdPath`)
  - Windows Command Prompt users were experiencing path failures with special characters
  - Now correctly escapes paths using CMD-specific escape rules
- Improved YAML parsing reliability in shell integration
  - Replaced fragile `grep -A 10` approach with robust `awk`-based parsing
  - No longer depends on hardcoded line limits
  - Added default values and proper fallback logic for auto-switch configuration
- Enhanced Go version extraction and validation across all shells
  - Now properly handles pre-release versions (e.g., `go1.21rc1`, `go1.22beta1`)
  - Added format validation to prevent malformed version strings from causing issues
  - More precise regex patterns: `\d+\.\d+(?:\.\d+)?` instead of `[\d\.]+`
- Fixed duplicate hook registration issues
  - Bash: Prevents multiple `__govman_check_dir_change` entries in `PROMPT_COMMAND` when sourcing `.bashrc` multiple times
  - Zsh: Prevents duplicate `chpwd` hooks using Zsh's array check
  - Fish: Clears existing `__govman_cd_hook` function before redefining
  - PowerShell: Prevents nested prompt function hijacking with `$Global:GovmanPromptInjected` flag

**Security Improvements:**
- **Critical:** Eliminated command injection vulnerabilities in shell integration
  - Bash/Zsh: Added strict regex validation for `eval` statements
    - Changed from unsafe `echo "$output" | grep` to safe `printf '%s\n' "$output" | grep`
    - Validates export commands match pattern: `^export PATH="[^"]*"$` before eval
  - PowerShell: Added strict validation for `Invoke-Expression`
    - Validates PATH commands match expected format: `^\$env:PATH\s*=\s*"[^"]+"\s*\+\s*\$env:PATH$`
    - Double validation (filter + regex match) before executing
  - Fish: Improved pattern matching for `fish_add_path` commands
- Enhanced input validation across all shell `SetupCommands` functions
- All export/PATH commands are now validated before execution
- Improved regex patterns to prevent injection through malformed PATH values
- Better escaping for all special characters in path handling

---

### v1.0.0

**Release Date:** November 01, 2025

**Highlights:**
- 🎉 Initial stable release
- Cross-platform support (Linux, macOS, Windows)
- Intelligent shell integration
- Automatic version switching
- Fast parallel downloads
- Project-specific version management

**Features:**

**Core Features:**
- Complete Go version management system (install, uninstall, switch versions)
- Cross-platform support: Linux (amd64, arm64), macOS (amd64, arm64/Apple Silicon), Windows (amd64, arm64)
- Project-specific versions via `.govman-goversion` files
- System-wide default version (persistent across shell sessions)
- Session-only activation (temporary version switching)

**Commands:**
- `govman install <version>` - Install Go versions with intelligent caching
- `govman uninstall <version>` - Remove installed Go versions
- `govman use <version>` - Switch Go versions (session, default, or local)
- `govman list` - Display installed versions
- `govman list --remote` - Show available versions from go.dev
- `govman current` - Show currently active Go version
- `govman info <version>` - Display detailed version information
- `govman clean` - Remove download cache
- `govman init` - Set up shell integration
- `govman selfupdate` - Update govman to latest version
- `govman refresh` - Manually trigger version refresh

**Shell Integration:**
- Multi-shell support (Bash, Zsh, Fish, PowerShell, Command Prompt)
- Automatic version switching on directory change
- Smart PATH management without shell restart
- Hook integration (PROMPT_COMMAND, chpwd, PWD events, Set-Location)
- Wrapper functions for seamless `govman use` execution

**Download & Installation:**
- Parallel downloads with configurable max connections
- Resume capability for interrupted downloads
- Intelligent caching to avoid re-downloading
- SHA-256 checksum verification
- Real-time progress bars with speed and ETA
- Mirror support for restricted regions
- Automatic retry logic

**Configuration:**
- YAML configuration file (`~/.govman/config.yaml`)
- Customizable install and cache directories
- Download options (parallel, timeout, retry settings)
- Auto-switch control
- Mirror configuration
- API caching (10-minute expiry)

**Architecture:**
- CLI framework (Cobra)
- Configuration management (Viper)
- Modular packages (cli, manager, downloader, golang, shell, logger, config)
- Smart version resolution ("latest", partial versions like 1.25 → 1.25.1)
- Cross-platform symlink management
- Multi-format archive extraction (tar.gz, zip)

**Security:**
- No root/admin privileges required
- Directory traversal protection
- HTTPS-only connections
- SHA-256 checksum verification for all downloads
- Secure defaults
- All downloads verified with SHA-256 checksums
- HTTPS-only connections to go.dev and github.com

**Supported Platforms:**
- Linux (amd64, arm64)
- macOS (amd64, arm64/Apple Silicon)
- Windows (amd64, arm64)

**Supported Shells:**
- Bash
- Zsh
- Fish
- PowerShell
- Command Prompt (limited support)

## Development Versions

### dev

Development builds track the main branch.

**Features in Development:**
- Continuous improvements and bug fixes
- Performance optimizations
- Enhanced error messages

## Release Process

1. Update `CHANGELOG.md` and `docs/release-notes.md`
2. Create git tag: `git tag -a v1.0.0 -m "Release v1.0.0"`
3. Push tag: `git push origin v1.0.0`
4. GitHub Actions builds and publishes binaries
5. Release notes published on GitHub

## Upgrade Path

### From Development Version to Stable

```bash
# Development versions cannot auto-update
# Reinstall from release:
curl -fsSL https://raw.githubusercontent.com/justjundana/govman/main/scripts/install.sh | bash
```

### Between Stable Versions

```bash
govman selfupdate
```

## Breaking Changes

No breaking changes in v1.0.0 (initial release).

## Deprecation Policy

- Features will be marked deprecated for at least one minor version before removal
- Deprecated features will show warnings with migration guidance
- Breaking changes only in major version updates (2.0.0, 3.0.0, etc.)

## Security Releases

Security issues are addressed as soon as possible:
- Critical: Patch release within 24 hours
- High: Patch release within 7 days
- Medium/Low: Included in next scheduled release

## Platform-Specific Notes

### Windows
- PowerShell 5.1+ supported
- Windows 10+ recommended
- Command Prompt has limited features

### macOS
- Apple Silicon (M1/M2/M3) fully supported
- Older Go versions (< 1.16) use Rosetta 2 on ARM

### Linux
- Works on all major distributions
- No specific kernel required
- arm64 fully supported

## Known Issues

Track known issues on [GitHub Issues](https://github.com/justjundana/govman/issues).

## Reporting Issues

Report bugs with:
- govman version (`govman --version`)
- Operating system and version
- Shell type and version
- Steps to reproduce
- Expected vs actual behavior
