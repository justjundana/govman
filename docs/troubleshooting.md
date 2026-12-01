# Troubleshooting

Common issues and their solutions.

## Installation Issues

### Permission Denied During Installation

**Symptoms:**
```
Error: Permission denied: cannot write to /usr/local/bin
Error: failed to install: permission denied
```

**Solution:**

govman does NOT require sudo. It installs to your home directory:

```bash
# Correct installation (no sudo):
curl -fsSL https://raw.githubusercontent.com/justjundana/govman/main/scripts/install.sh | bash

# NOT this:
# sudo curl -fsSL https://raw.githubusercontent.com/justjundana/govman/main/scripts/install.sh | bash
```

If you get permission errors in `~/.govman`:
```bash
chmod -R u+w ~/.govman
```

### curl or wget Not Found

**Symptoms:**
```
bash: curl: command not found
bash: wget: command not found
```

**Solution:**

Install curl or wget:

```bash
# Ubuntu/Debian
sudo apt-get update
sudo apt-get install curl

# RHEL/CentOS/Fedora
sudo yum install curl

# macOS (if somehow missing)
brew install curl
```

### Installation Script Fails to Download

**Symptoms:**
```
Failed to download installation script
Connection refused
```

**Solution:**

1. Check internet connection
2. Verify firewall allows HTTPS to github.com
3. Try alternative download method:
   ```bash
   wget https://raw.githubusercontent.com/justjundana/govman/main/scripts/install.sh
   bash install.sh
   ```

## Shell Integration Issues

### govman use Doesn't Update PATH in Current Session

**Symptoms:**
```bash
govman use 1.25.1
go version  # Still shows old version
```

**Cause:** Shell wrapper function not loaded.

**Solution:**

1. Initialize shell integration:
   ```bash
   govman init
   ```

2. Reload your shell:
   ```bash
   source ~/.bashrc  # Bash
   source ~/.zshrc   # Zsh
   source ~/.config/fish/config.fish  # Fish
   . $PROFILE  # PowerShell
   ```

3. Verify wrapper exists:
   ```bash
   type govman  # Should show it's a function
   ```

### Fish Still Uses an Old Go Version After `govman use`

**Symptoms:**

```fish
govman use 1.20
go version  # Still reports the previous version
```

**Cause:** Older Fish integration accepted only `fish_add_path -p "..."`, while current releases emit `fish_add_path -g -P -p -m "..."`. A running shell that still holds the old wrapper rejects the command. Additionally, old releases added every activated toolchain to universal `fish_user_paths`, and paths already present are not reordered without `-m`. Fish 3.2.0 also needs `-g`; with `-P` alone, `fish_add_path` only changed a function-local `PATH`.

**Solution:**

1. Regenerate the Fish integration and start a new shell:
   ```fish
   govman init --force --shell fish
   exec fish
   ```

2. Inspect universal paths and remove Go toolchain entries left by old releases:
   ```fish
   echo $fish_user_paths

   set -l stale_go_paths (string match -r '.*/\.govman/versions/go[^/]+/bin$' $fish_user_paths)
   for p in $stale_go_paths
       set -e fish_user_paths[(contains -i -- $p $fish_user_paths)]
   end
   ```

3. Verify that the new wrapper is loaded and that activation moves the selected toolchain to the front:
   ```fish
   type govman                  # Should show a function definition, not the govman binary
   govman use 1.20
   echo $PATH[1]                # Should be the go1.20 bin directory
   ```

### Auto-Switching Not Working

**Symptoms:**
```bash
cd project-with-govman-version
go version  # Doesn't switch automatically
```

**Diagnosis:**

1. Check if auto-switch function exists:
   ```bash
   type govman_auto_switch
   ```

2. Check config:
   ```bash
   cat ~/.govman/config.yaml | grep -A 3 auto_switch
   ```

3. Verify `.govman-goversion` format:
   ```bash
   cat .govman-goversion  # Should contain only version number, e.g., "1.25.1" or partial "1.25"
   ```

**Solution:**

1. Ensure shell integration is initialized:
   ```bash
   govman init --force
   source ~/.bashrc  # or appropriate config
   ```

2. Enable auto-switch in config:
   ```yaml
   auto_switch:
     enabled: true
   ```

3. Test manually:
   ```bash
   govman_auto_switch
   ```

### Command Not Found After Installation

**Symptoms:**
```bash
govman: command not found
```

**Solution:**

1. Check if binary exists:
   ```bash
   ls -la ~/.govman/bin/govman
   ```

2. Add to PATH manually:
   ```bash
   export PATH="$HOME/.govman/bin:$PATH"
   ```

3. Make permanent (add to shell config):
   ```bash
   echo 'export PATH="$HOME/.govman/bin:$PATH"' >> ~/.bashrc
   source ~/.bashrc
   ```

4. Or reinitialize:
   ```bash
   govman init
   ```

## Version Management Issues

### "No Go version is currently active"

**Symptoms:**
```bash
govman current
# Error: no Go version is currently active
```

**Solution:**

```bash
# List installed versions
govman list

# If no versions installed:
govman install latest

# Activate a version
govman use latest --default
```

### "go version X is not installed"

**Symptoms:**
```bash
govman use 1.25.1
# Error: go version 1.25.1 is not installed
```

**Solution:**

```bash
# Install the version first
govman install 1.25.1

# Then use it
govman use 1.25.1
```

### Cannot Uninstall Currently Active Version

**Symptoms:**
```bash
govman uninstall 1.25.1
# Error: cannot uninstall currently active version 1.25.1
```

**Solution:**

Switch to a different version first:

```bash
# Switch to another installed version
govman use 1.24.0 --default

# Or install and switch to a new version
govman install latest
govman use latest --default

# Now uninstall
govman uninstall 1.25.1
```

## Download Issues

### Download Fails or Times Out

**Symptoms:**
```
Error: failed to download: context deadline exceeded
Error: download failed with status 503
```

**Solution:**

1. Check internet connection
2. Retry (govman auto-retries):
   ```bash
   govman install 1.25.1
   ```

3. Increase timeout:
   ```yaml
   # ~/.govman/config.yaml
   download:
     timeout: 600s  # 10 minutes
     retry_count: 5
   ```

4. If your organization provides a compatible controlled endpoint, configure it explicitly:
   ```yaml
   go_releases:
     api_url: https://go-releases.example/api?include=all
     download_url: https://go-releases.example/dl/%s
   ```

### Checksum Verification Failed

**Symptoms:**
```
Error: checksum verification failed
Error: checksum mismatch: expected abc123, got def456
```

**Cause:** Corrupted download.

**Solution:**

```bash
# Clean cache and retry
govman clean
govman install 1.25.1
```

### Slow Downloads

**Solution:**

1. Increase `download.timeout` for a slow connection.
2. Confirm that proxies and the configured Go release endpoint are healthy.
3. Retry later if the upstream returns transient status codes.

Parallel and mirror compatibility fields do not change download behavior in v1.3.4.

## PATH and Environment Issues

### Multiple Go Installations in PATH

**Symptoms:**
```bash
which go
# /usr/local/go/bin/go  (not govman's)

go version
# Not the expected version
```

**Solution:**

Ensure `~/.govman/bin` appears first in PATH:

```bash
# Check PATH order
echo $PATH | tr ':' '\n'

# Prepend govman to PATH in shell config
export PATH="$HOME/.govman/bin:$PATH"

# Not this:
# export PATH="$PATH:$HOME/.govman/bin"  # Wrong! Goes at end
```

For Fish, use the same flags as the generated integration so an existing entry is moved rather than duplicated:

```fish
fish_add_path -g -P -p -m "$HOME/.govman/bin"
echo $PATH[1]
```

### GOPATH/GOROOT Conflicts

**Symptoms:**
```
Warning: GOROOT environment variable is set
go: cannot find GOROOT directory
```

**Solution:**

1. Unset GOROOT (govman manages it):
   ```bash
   unset GOROOT
   ```

2. Remove from shell config if manually set:
   ```bash
   # Remove these lines from ~/.bashrc
   # export GOROOT=/usr/local/go
   # export GOPATH=$HOME/go
   ```

3. Let Go manage GOPATH automatically

### go env Shows Wrong GO ROOT

**Symptoms:**
```bash
go env GOROOT
# /usr/local/go  (not govman's Go)
```

**Solution:**

```bash
# Check which go binary is being used
which go

# Should be: ~/.govman/versions/goX.X.X/bin/go

# If not, fix PATH order
export PATH="$HOME/.govman/bin:$PATH"
```

### Shell Version Is Not Detected Automatically

**Symptoms:**

The shell starts with errors such as `fish_add_path: command not found`, or the generated integration has no effect on an older shell.

**Cause:** govman detects the shell **type**, not the shell **version**. It does not compare `BASH_VERSION`, `FISH_VERSION`, or `$PSVersionTable`, so it cannot warn before an unsupported shell sources the generated configuration.

**Solution:** Check the tested minimums in [Shell Compatibility](shell-compatibility.md). Current floors are Bash 3.2+, Zsh 5.x, Fish 3.2+, PowerShell 5.1+ on Windows, and Command Prompt on Windows 10 / Server 2016+. Upgrade the shell or use a supported shell.

## Windows-Specific Issues

### PowerShell Profile Does Not Load After `govman init`

**Symptoms:**

```text
Variable reference is not valid. ':' was not followed by a valid variable name character.
Consider using ${} to delimit the name.
```

The profile fails to load, so the govman PATH entry and wrapper are missing.

**Cause:** Older releases generated `$projectFile:` in the warning line. PowerShell parses that as a drive-qualified variable and rejects the entire profile.

**Solution:**

1. Upgrade govman to a release containing the `${projectFile}:` fix.
2. Regenerate the profile:
   ```powershell
   govman init --force --shell powershell
   . $PROFILE
   ```
3. If both `pwsh` and `powershell` are installed, check which profile was written. govman currently prefers the PowerShell 7 profile; a Windows PowerShell 5.1 user may need to copy the generated block into their own `$PROFILE`.

See [Shell Compatibility](shell-compatibility.md) for the PowerShell 5.1 caveats.

### "Set-ExecutionPolicy" Error (PowerShell)

**Symptoms:**
```
cannot be loaded because running scripts is disabled
```

**Solution:**

```powershell
Set-ExecutionPolicy RemoteSigned -Scope CurrentUser
```

### govman Not Found After Installation (Windows)

**Symptoms:**
```cmd
'govman' is not recognized as an internal or external command
```

**Solution:**

1. Add to PATH manually:
   - Open "Environment Variables"
   - Edit user PATH
   - Add: `%USERPROFILE%\.govman\bin`

2. Restart Command Prompt/PowerShell

3. Or use installer's automatic PATH setup:
   ```powershell
   govman init
   ```

### Auto-Switch Not Working in Command Prompt

**Expected:** Command Prompt (cmd.exe) does not support auto-switching.

**Solution:**

Use PowerShell instead, or manually run:
```cmd
govman use <version>
```

### Auto-Switch Repeats in Git Bash (Windows)

**Symptoms:** Entering a project whose `.govman-goversion` matches the active Go version still prints `Auto-switching to Go ...` or runs `govman use`.

**Cause:** Older releases compared the Windows install root (`C:\Users\...`) with the MSYS path reported by `command -v go` (`/c/Users/...`). The active version was treated as unknown, so the hook switched unnecessarily.

**Solution:**

1. Upgrade to a release with Git Bash path normalization.
2. Regenerate the Bash integration:
   ```bash
   govman init --force --shell bash
   source ~/.bashrc
   ```

## macOS-Specific Issues

### "govman" Cannot Be Opened (macOS Security)

**Symptoms:**
```
"govman" cannot be opened because it is from an unidentified developer
```

**Solution:**

```bash
# Remove quarantine attribute
xattr -d com.apple.quarantine ~/.govman/bin/govman

# Or allow in System Preferences
# System Preferences → Security & Privacy → General → Allow
```

###Rosetta Issues on Apple Silicon

**Symptoms:**
```
Bad CPU type in executable
```

**Solution:**

govman automatically handles this. If issues persist:

```bash
# Reinstall govman
curl -fsSL https://raw.githubusercontent.com/justjundana/govman/main/scripts/install.sh | bash

# Verify architecture
file ~/.govman/bin/govman
# Should show: Mach-O 64-bit executable arm64
```

## CI/CD Issues

### govman Not Found in CI

**Cause:** PATH not set or govman not installed.

**Solution:**

```yaml
# GitHub Actions example
- name: Install govman
  run: |
    curl -fsSL https://raw.githubusercontent.com/justjundana/govman/main/scripts/install.sh | bash
    echo "$HOME/.govman/bin" >> $GITHUB_PATH

- name: Verify
  run: govman --version
```

### Permission Errors in Docker

**Solution:**

Run as non-root user:

```dockerfile
# Create non-root user
RUN useradd -m govman
USER govman

# Install to user directory
RUN curl -fsSL https://raw.githubusercontent.com/justjundana/govman/main/scripts/install.sh | bash
```

## Network and Proxy Issues

### Corporate Proxy Blocks Downloads

**Solution:**

Set proxy environment variables:

```bash
export HTTP_PROXY=http://proxy.corp.com:8080
export HTTPS_PROXY=http://proxy.corp.com:8080
export NO_PROXY=localhost,127.0.0.1,.corp.local

govman install latest
```

### SSL Certificate Errors

**Symptoms:**
```
Error: x509: certificate signed by unknown authority
```

**Solution:**

1. Update CA certificates:
   ```bash
   # Ubuntu
   sudo apt-get update
   sudo apt-get install ca-certificates

   # macOS
   # Usually not needed; check system time is correct
   ```

2. If behind corporate proxy with SSL inspection, contact IT

## Debugging Commands

### Verbose Mode

```bash
govman --verbose install 1.25.1
govman --verbose list --remote
```

### Check Configuration

```bash
cat ~/.govman/config.yaml
```

### Verify Shell Integration

```bash
# Check if functions are loaded
type govman
type govman_auto_switch

# Check shell config
grep -A 50 "GOVMAN" ~/.bashrc
```

### Inspect Cache

```bash
ls -lah ~/.govman/cache/
```

### Check Symlinks

```bash
ls -la ~/.govman/bin/go
```

## Getting Help

### Collect Debug Information

When reporting issues, include:

```bash
# govman version
govman --version

# OS and version
uname -a  # Linux/macOS
ver       # Windows

# Shell type and version
echo $SHELL
$SHELL --version

# Go version
go version

# PATH
echo $PATH

# Config
cat ~/.govman/config.yaml

# Installed versions
govman list

# Permissions
ls -la ~/.govman/
```

### Common Log Locations

```bash
# Installation logs (if saved)
~/.govman/install.log

# Shell config
~/.bashrc, ~/.zshrc, ~/.config/fish/config.fish, $PROFILE
```

### Reinstall govman

If all else fails:

```bash
# Uninstall (keeps Go versions)
curl -fsSL https://raw.githubusercontent.com/justjundana/govman/main/scripts/uninstall.sh | bash  # Choose minimal removal

# Reinstall
curl -fsSL https://raw.githubusercontent.com/justjundana/govman/main/scripts/install.sh | bash

# Reinitialize
govman init
source ~/.bashrc
```

If an interrupted removal left only profile markers or an invalid `~/.govman/bin/govman`, rerunning the installer repairs those traces automatically; a manual uninstall is not required first.

### Reset to Defaults

```bash
# Backup current config
cp ~/.govman/config.yaml ~/.govman/config.yaml.backup

# Remove config (will recreate with defaults)
rm ~/.govman/config.yaml

# Next govman command recreates it
govman --version
```

### "invalid keys" Error After Upgrading

**Symptom:** After upgrading govman, commands fail with errors such as:

```text
Error: failed to load config: failed to unmarshal config: decoding failed due to the following error(s):

'download' has invalid keys: maxconnections, retrycount, retrydelay
'auto_switch' has invalid keys: projectfile
'shell' has invalid keys: autodetect
'go_releases' has invalid keys: apiurl, cacheexpiry, downloadurl
'self_update' has invalid keys: githubapiurl, githubreleasesurl
```

**Cause:** The config file was written by a govman release before v1.3.4, which used key names without underscores (`maxconnections`, `projectfile`, `autodetect`, `apiurl`, ...). Current releases use strict decoding and reject unknown keys.

**Solution:** Upgrading to v1.3.5 or later fixes this automatically — the legacy keys are migrated to their current snake_case names on the first load, and the original contents are preserved as `~/.govman/config.yaml.migrated.bak`. Simply run any govman command.

If you cannot upgrade yet, edit `~/.govman/config.yaml` manually: rename `maxconnections` → `max_connections`, `retrycount` → `retry_count`, `retrydelay` → `retry_delay`, `projectfile` → `project_file`, `autodetect` → `auto_detect`, `apiurl` → `api_url`, `downloadurl` → `download_url`, `cacheexpiry` → `cache_expiry`, `githubapiurl` → `github_api_url`, and `githubreleasesurl` → `github_releases_url`. Keep the values unchanged.
