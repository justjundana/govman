# Shell Integration

govman provides intelligent shell integration for automatic Go version management. For the tested shell-version matrix, status labels, and known gaps, see [Shell Compatibility](shell-compatibility.md).

## Features

- **Automatic version switching** based on `.govman-goversion` files
- **Smart PATH management** for Go binaries
- **Wrapper functions** for seamless `govman use` execution
- **Project-aware** version detection
- **Non-intrusive** configuration with easy removal
- **Security hardened** with input validation and command injection prevention (v1.1.0+)
- **Robust YAML parsing** with fallback mechanisms (v1.1.0+)
- **Duplicate prevention** for hook registration (v1.1.0+)

## Supported Shells

| Shell      | Platform    | Auto-Switch | Wrapper | Hook Mechanism   |
|------------|-------------|-------------|---------|------------------|
| Bash       | Linux/macOS | ✅           | ✅       | PROMPT_COMMAND   |
| Zsh        | Linux/macOS | ✅           | ✅       | chpwd hook       |
| Fish       | Linux/macOS | ✅           | ✅       | Native events    |
| PowerShell | Windows     | ✅           | ✅       | Set-Location hook|
| Cmd        | Windows     | ❌           | Partial | Not supported    |

Tested floors: Bash 3.2+, Zsh 5.x, Fish 3.2+, PowerShell 5.1+ with caveats, and Command Prompt on Windows 10 / Server 2016+. See [Shell Compatibility](shell-compatibility.md) for the evidence and unsupported combinations.

## Setup

### Automatic Setup

```bash
govman init
```

This automatically:
1. Detects your current shell
2. Adds integration code to your shell config file
3. Sets up PATH and environment variables
4. Enables automatic version switching

### Manual Shell Selection

```bash
# Specify a shell explicitly
govman init --shell bash
govman init --shell zsh
govman init --shell fish
govman init --shell powershell
govman init --shell cmd
```

### Force Reinitialization

```bash
# Overwrites existing configuration
govman init --force
```

## Shell Configuration Files

govman modifies these files based on your shell:

- **Bash**: `~/.bashrc`, `~/.bash_profile`, or `~/.profile`
- **Zsh**: `~/.zshrc`
- **Fish**: `~/.config/fish/config.fish`
- **PowerShell**: `Microsoft.PowerShell_profile.ps1` under `Documents\PowerShell` for PowerShell 7, or under `Documents\WindowsPowerShell` for Windows PowerShell 5.1. `$PROFILE` is the authoritative path; see [Shell Compatibility](shell-compatibility.md) for the profile-selection caveat.
- **Cmd**: Creates wrapper batch file (limited functionality)



## How Auto-Switching Works

### Directory Change Detection

When you navigate to a directory, govman:

1. Checks for `.govman-goversion` file in current directory
2. Reads the required Go version from the file
3. Compares with currently active version
4. Automatically switches if different
5. Updates PATH to use the correct Go binary

### Activation Priority

govman resolves the active version in this order:

1. **Session-only**: Temporary activation via `govman use`
2. **Project-local**: `.govman-goversion` file in the current directory
3. **System-default**: Global version set via `govman use --default`


## Security & Reliability Improvements (v1.1.0+)

### Command Injection Prevention

All shell integration code includes strict validation before executing commands:

- **Bash/Zsh**: Uses `printf` instead of `echo` and validates export commands against regex pattern `^export PATH="[^"]*"$` before `eval`
- **PowerShell**: Validates PATH commands match `^\$env:PATH\s*=\s*"[^"]+"\s*\+\s*\$env:PATH$` before `Invoke-Expression`
- **Fish**: Validates the exact `fish_add_path` form, accepting both legacy and current generated commands

### Robust YAML Parsing

Configuration parsing is now more reliable:

- Uses `awk`-based parsing instead of fragile `grep -A 10` approach
- No dependency on hardcoded line limits
- Includes default values and fallback logic
- Handles edge cases in YAML structure

### Duplicate Prevention

Hook registration prevents issues from multiple config sourcing:

- **Bash**: Checks if `__govman_check_dir_change` already exists in `PROMPT_COMMAND`
- **Zsh**: Validates hook not in `chpwd_functions` array before adding
- **Fish**: Removes existing function before redefining
- **PowerShell**: Uses `$Global:GovmanPromptInjected` flag to track prompt injection

### Version Validation

Go version extraction includes format validation:

- More precise regex patterns: `\d+\.\d+(?:\.\d+)?` 
- Validates extracted version matches expected format
- Properly handles pre-release versions (rc, beta)
- Prevents issues from malformed version strings
## Shell Integration Code

> **Note:** The code examples below reflect the latest security improvements and robustness enhancements from v1.1.0.

### Bash/Zsh

```bash
# GOVMAN - Go Version Manager
export PATH="$HOME/.govman/bin:$PATH"

# Ensure GOBIN and GOPATH/bin are available
if [ -n "$GOBIN" ]; then export PATH="$GOBIN:$PATH"; fi
if command -v go > /dev/null 2>&1; then export PATH="$(go env GOPATH)/bin:$PATH"; fi
export PATH="$HOME/go/bin:$PATH"
export GOTOOLCHAIN=local

# Wrapper function for automatic PATH execution
govman() {
    local govman_bin="$HOME/.govman/bin/govman"
    if [[ ("$1" == "use" && "$#" -ge 2 && "$2" != "--help" && "$2" != "-h") || "$1" == "refresh" ]]; then
        local output
        output="$("$govman_bin" "$@" 2>&1)"
        local exit_code=$?
        if [[ $exit_code -eq 0 ]]; then
            # Security: Use printf instead of echo, validate format before eval
            local export_cmd=$(printf '%s\n' "$output" | grep -E '^export PATH=' | head -n 1)
            if [[ -n "$export_cmd" && "$export_cmd" =~ ^export\ PATH=\"[^\"]*\"$ ]]; then
                eval "$export_cmd"
                echo "✓ Go version switched successfully"
                return 0
            fi
        else
            echo "$output" >&2
            return $exit_code
        fi
    fi
    "$govman_bin" "$@"
}

# Auto-switch Go versions based on .govman-goversion file
govman_auto_switch() {
    # Check if auto-switch is enabled in config (improved YAML parsing)
    local config_file="$HOME/.govman/config.yaml"
    local auto_switch_enabled="true"
    if [[ -f "$config_file" ]]; then
        auto_switch_enabled=$(awk '/^auto_switch:/,/^[^ ]/ {if (/^[[:space:]]*enabled:/) {print $2; exit}}' "$config_file" 2>/dev/null | tr -d '[:space:]')
        [[ -z "$auto_switch_enabled" ]] && auto_switch_enabled="true"
    fi
    if [[ "$auto_switch_enabled" != "true" ]]; then
        return 0
    fi

    # Check file exists and is non-empty (-s), handle permission errors
    if [[ -s .govman-goversion ]]; then
        local required_version
        required_version=$(cat .govman-goversion 2>/dev/null | tr -d '\n\r' | sed 's/^[[:space:]]*//;s/[[:space:]]*$//')
        if [[ $? -ne 0 ]] || [[ -z "$required_version" ]]; then
            return 0
        fi

        # Validate version format (e.g., 1.25, 1.25.1, 1.25rc1)
        if [[ ! "$required_version" =~ ^[0-9]+\.[0-9]+(\.?[0-9]*)(-?(rc|beta|alpha)[0-9]*)?$ ]]; then
            echo "Warning: Invalid version format in .govman-goversion: $required_version" >&2
            return 0
        fi

        # Skip go version call if we already matched this version
        if [[ "$required_version" == "$__govman_last_version" ]]; then
            return 0
        fi

        if ! command -v go > /dev/null 2>&1; then
            echo "Go not found. Switching to Go $required_version..."
            govman use "$required_version" > /dev/null 2>&1 || {
                echo "Warning: Failed to switch to Go $required_version. Install it with 'govman install $required_version'" >&2
            }
            return
        fi

        # Improved version extraction with validation
        local current_version=$(go version 2>/dev/null | awk '{print $3}' | sed -E 's/^go//; s/([0-9]+\.[0-9]+(\.[0-9]+)?).*/\1/')
        if [[ ! "$current_version" =~ ^[0-9]+\.[0-9]+(\.[0-9]+)?$ ]]; then current_version=""; fi
        # If required_version is major.minor only, truncate current_version for comparison
        local compare_version="$current_version"
        if [[ ! "$required_version" == *.*.* ]]; then compare_version="${current_version%%.*}.${current_version#*.}"; compare_version="${compare_version%%.*}"; fi
        if [[ -n "$current_version" && "$compare_version" != "$required_version" ]]; then
            echo "Auto-switching to Go $required_version (required by .govman-goversion)"
            govman use "$required_version" > /dev/null 2>&1 || {
                echo "Warning: Failed to switch to Go $required_version. Install it with 'govman install $required_version'" >&2
            }
            __govman_last_version="$required_version"
        elif [[ -n "$current_version" ]]; then
            __govman_last_version="$required_version"
        fi
    fi
}

# Bash-specific: Hook into PROMPT_COMMAND for directory changes
__govman_prev_pwd="$PWD"
__govman_check_dir_change() {
    if [[ "$PWD" != "$__govman_prev_pwd" ]]; then
        __govman_prev_pwd="$PWD"
        govman_auto_switch
    fi
}

# Add to PROMPT_COMMAND (prevents duplicates on re-source)
if [[ ! "$PROMPT_COMMAND" =~ __govman_check_dir_change ]]; then
    if [[ -z "$PROMPT_COMMAND" ]]; then
        PROMPT_COMMAND="__govman_check_dir_change"
    else
        PROMPT_COMMAND="__govman_check_dir_change;$PROMPT_COMMAND"
    fi
fi

# Run auto-switch on shell startup
govman_auto_switch
# END GOVMAN
```

### Zsh

Zsh uses the `chpwd` hook instead of `PROMPT_COMMAND`:

```bash
# Zsh-specific: Hook into chpwd for directory changes (prevents duplicates)
autoload -U add-zsh-hook
if [[ ! "${chpwd_functions[(r)govman_auto_switch]}" ]]; then
    add-zsh-hook chpwd govman_auto_switch
fi
```

### Fish

```fish
# GOVMAN - Go Version Manager
# -P keeps the entry out of universal fish_user_paths; -m moves an existing
# entry to the front so stale Go version paths cannot win.
fish_add_path -g -P -p -m "$HOME/.govman/bin"
set -gx GOTOOLCHAIN local

# Ensure GOBIN and GOPATH/bin are available
if test -n "$GOBIN"; and test -d "$GOBIN"; fish_add_path -a "$GOBIN"; end
if type -q go; set -l gopath (go env GOPATH 2>/dev/null); if test -n "$gopath"; and test -d "$gopath/bin"; fish_add_path -a "$gopath/bin"; end; end
set -l homegobin "$HOME/go/bin"; if test -d "$homegobin"; fish_add_path -a "$homegobin"; end

# Wrapper function for automatic PATH execution
function govman
    set govman_bin "$HOME/.govman/bin/govman"
    if test "$argv[1]" = "refresh"; or begin; test "$argv[1]" = "use"; and test (count $argv) -ge 2; and test "$argv[2]" != "--help"; and test "$argv[2]" != "-h"; end
        set output ($govman_bin $argv 2>&1)
        set exit_code $status
        if test $exit_code -eq 0
            for line in $output
                if string match -qr '^fish_add_path(?: -g)?(?: -P)? -p(?: -m)? "[^"]+"$' -- $line
                    eval $line
                    echo "✓ Go version switched successfully"
                    return 0
                end
           end
        else
            for line in $output
                echo $line >&2
            end
            return $exit_code
        fi
    end
    $govman_bin $argv
end

# Auto-switch Go versions based on .govman- version file
function govman_auto_switch
   # Implementation follows same logic as bash
end

# Fish event for directory changes
function __govman_cd_hook --on-variable PWD
    govman_auto_switch
end

# Run auto-switch on shell startup
govman_auto_switch
# END GOVMAN
```

> **Fish 3.2 or newer is required** for `fish_add_path -g -P -m`. Activation is
> session-scoped: `govman use` changes `PATH` but does not write the selected
> toolchain into universal `fish_user_paths`. Because `-m` moves an existing
> directory to the front, a version path left in `PATH` or `fish_user_paths`
> by an older release can no longer shadow the selected one.
>
> Existing Fish integrations must be regenerated after upgrading:
>
> ```fish
> govman init --force --shell fish
> exec fish
> ```

### PowerShell

```powershell
# GOVMAN - Go Version Manager
$env:PATH = "$env:USERPROFILE\.govman\bin;$env:PATH"
$env:GOTOOLCHAIN = "local"

# Wrapper function for automatic PATH execution
function govman {
    $govman_bin = "$env:USERPROFILE\.govman\bin\govman.exe"
    if (($args[0] -eq 'refresh') -or ($args.Count -ge 2 -and $args[0] -eq 'use' -and $args[1] -ne '--help' -and $args[1] -ne '-h')) {
        try {
            $output = & $govman_bin @args 2>&1
            if ($LASTEXITCODE -eq 0) {
                $pathCmd = $output | Where-Object { $_ -match '^\\$env:PATH\\s*=\\s*\"[^\"]+\"\\s*\\+\\s*\\$env:PATH$' } | Select-Object -First 1
                if ($pathCmd -and $pathCmd -match '^\\$env:PATH\\s*=\\s*\"[^\"]+\"\\s*\\+\\s*\\$env:PATH$') {
                    Invoke-Expression $pathCmd
                    Write-Host '✓ Go version switched successfully' -ForegroundColor Green
                    return
                }
            } else {
                $output | ForEach-Object { Write-Error $_ }
                return
            }
        } catch {
            Write-Error $_.Exception.Message
            return
        }
    }
    & $govman_bin @args
}

# Auto-switch function
function Invoke-GovmanAutoSwitch {
    # Implementation follows same logic as bash
}

# Hook into Set-Location (cd)
$global:__GovmanPreviousLocation = Get-Location
function prompt {
    $currentLocation = Get-Location
    if ($currentLocation.Path -ne $global:__GovmanPreviousLocation.Path) {
        $global:__GovmanPreviousLocation = $currentLocation
        Invoke-GovmanAutoSwitch
    }
    # Call original prompt
}

# Run auto-switch on shell startup
Invoke-GovmanAutoSwitch
# END GOVMAN
```

> **PowerShell caveats:** The generated profile is parse-verified on PowerShell 7.6.9 and syntax-checked for Windows PowerShell 5.1, but not runtime-tested on 5.1. If both `pwsh` and `powershell` are installed, govman currently targets the PowerShell 7 profile; a 5.1 user may need to copy the generated block into their own `$PROFILE`. See [Shell Compatibility](shell-compatibility.md).
>
> Releases before this fix generated `$projectFile:` in the warning line. PowerShell parsed that as a drive-qualified variable and refused to load the profile. Regenerate an existing integration after upgrading:
>
> ```powershell
> govman init --force --shell powershell
> . $PROFILE
> ```

## Disabling Auto-Switch

### Temporarily

```bash
# Edit config
nano ~/.govman/config.yaml

# Set enabled to false
auto_switch:
  enabled: false
```

### Remove Shell Integration

```bash
# Edit your shell config file
nano ~/.bashrc  # or ~/.zshrc, etc.

# Remove the GOVMAN section (between # GOVMAN and # END GOVMAN markers)
```

Then restart your shell or run:

```bash
source ~/.bashrc  # or appropriate config file
```

## Troubleshooting

### Auto-Switch Not Working

1. **Check shell integration**:
   ```bash
   type govman_auto_switch
   ```
   Should show the function definition.

2. **Verify config**:
   ```bash
   cat ~/.govman/config.yaml | grep -A 3 auto_switch
   ```
   Ensure `enabled: true`.

3. **Check .govman-goversion file**:
   ```bash
   cat .govman-goversion
   ```
   Should contain only the version number (e.g., `1.25.1`).

4. **Test manually**:
   ```bash
   govman_auto_switch
   ```

### PATH Not Updated

If `govman use` doesn't update PATH in current session:

1. **Use the wrapper function**:
   Ensure you're calling `govman` (the shell function), not the binary directly.

2. **Check wrapper function**:
   ```bash
   type govman
   ```
   Should show it's a function, not an alias or binary.

3. **Reinitialize shell integration**:
   ```bash
   govman init --force
   source ~/.bashrc
   ```

   For Fish, regenerate the integration and start a new shell so the old
   wrapper function is replaced:
   ```fish
   govman init --force --shell fish
   exec fish
   ```

When the wrapper is working, `govman use` suppresses its `eval` hint because
the PATH command is applied automatically. If the hint appears, the call
bypassed the wrapper (for example, by using the absolute binary path) or the
integration is not loaded.

### Command Prompt (cmd.exe) Limitations

Windows Command Prompt has limited shell integration:
- No automatic version switching
- No wrapper function for PATH updates
- Manual `govman use` required in each session

**Recommendation**: Use PowerShell or Git Bash for full functionality.

## Best Practices

1. **Commit .govman-goversion to Git**:
   ```bash
   echo "1.25.1" > .govman-goversion
   git add .govman-goversion
   git commit -m "Set Go version to 1.25.1"
   ```

2. **Use .govman-goversion for Projects**:
   Ensure consistent Go versions across team members and CI/CD.

3. **Set System Default for Personal Projects**:
   ```bash
   govman use 1.25.1 --default
   ```

4. **Verify Integration After Updates**:
   After updating shell config or govman, verify integration works:
   ```bash
   cd /tmp
   echo "1.24.0" > .govman-goversion
   cd .  # Trigger auto-switch
   go version
   ```
