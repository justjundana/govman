# Shell Compatibility

This page records the shell versions govman was tested against and the evidence behind each result. It is a snapshot of the tested matrix, not a claim about every intermediate version.

Research snapshot: 2026-11-10, code at `fe5cb45` (branch `1.3.6`); final verification: 2026-11-11.

## Status labels

| Label | Meaning |
|---|---|
| Runtime verified | The generated integration was executed on the named shell version; startup PATH setup and `govman use` behavior were checked. |
| Static only | Generated output was reviewed or parsed, but not executed on that platform or version. |
| Supported with caveats | The integration was tested under the conditions listed, and at least one condition was not covered by a runtime test. |
| Blocked | A known failure prevents the integration from loading or working. |
| Untested | No evidence was collected for the version. |

## How govman detects shells

govman detects the shell **type**, not the shell **version**.

| Platform | Detection order | Version information used |
|---|---|---|
| Windows | `pwsh`, then `powershell`, then `cmd` | None |
| Unix-like | basename of `$SHELL`; `bash` or `sh` selects Bash, `zsh` selects Zsh, `fish` selects Fish; then Bash, Zsh, Fish fallback | None |

Code references:

- `internal/shell/shell.go` `Detect()` implements the table above.
- Bash, Zsh, Fish, and PowerShell `IsAvailable()` methods call `exec.LookPath` through `isCommandAvailable`; no shell binary is executed to query its version. `CmdShell.IsAvailable()` reports whether the OS is Windows.
- `internal/cli/init.go` prints `Auto-detected shell: <name>`. That is the shell type, not a version.
- `scripts/install.sh` uses `$ZSH_VERSION`, `$BASH_VERSION`, and `$FISH_VERSION` only to identify the shell family. It does not compare versions.

There is no `ZSH_VERSION`, `BASH_VERSION`, `FISH_VERSION`, or `$PSVersionTable` query in the Go code. As a result, govman cannot warn before an unsupported shell sources a generated configuration; the failure appears when the shell evaluates the generated commands.

## Compatibility matrix

| Shell | Documented floor | Status | Evidence |
|---|---|---|---|
| Fish | 3.2+ | Runtime verified | Runtime verified on 3.2.0, 3.3.1, and 4.9.3; 3.0.2 fails because `fish_add_path` is unavailable |
| Bash | 3.2+ | Runtime verified | Runtime verified on 3.2.39, 3.2.57 (GNU source compiled on Linux), and 5.3.20 |
| Zsh | 5.x | Runtime verified | Runtime verified on 5.9.2 only; older 5.x releases are untested |
| PowerShell | 5.1+ on Windows | Supported with caveats | Parse-verified on PowerShell 7.6.9; 5.1 syntax-checked; no native 5.1 runtime. Portable PowerShell 7 exited before executing commands under Wine 11.21 |
| cmd | Windows 10 / Server 2016+ | Static only | Wrapper reviewed statically. The windows/amd64 binary ran under Wine 11.21 for version, install, info, and uninstall guards, but Wine's incomplete `findstr` prevented wrapper PATH application; no native Windows runtime. Floor comes from the Go 1.26 release binary |

Known unsupported combinations:

- Fish 2.x.
- Bash 2.x.
- PowerShell versions older than 5.1.
- Windows 7 and Windows 8.1: the Go 1.26 release binary cannot run there.
- macOS versions older than 12: the Go 1.26 release binary cannot run there.
- POSIX `sh`, `dash`, and `ksh`: `Detect()` maps `sh` to Bash and does not generate a POSIX-compatible configuration.
- PowerShell integration on Linux or macOS: the generated profile path and `;` PATH separator are Windows-specific.
- Zsh 4.x and older: not tested.

## Fish

### Current behavior

The generated startup block contains:

```fish
fish_add_path -g -P -p -m "$HOME/.govman/bin"
```

`-g -P` changes the global `PATH` without writing the entry into universal `fish_user_paths`; `-P` alone is not enough on Fish 3.2.0, where it only changes a function-local `PATH`. `-p` prepends. `-m` moves an already-present directory to the front so a stale Go version path cannot shadow the selected toolchain. `govman use` prints the same form, and the generated wrapper applies it.

### Evidence

- `fish_add_path` is absent in the tested Fish 3.0.2 binary. The generated configuration fails at the first `fish_add_path` line and `PATH` is not updated.
- Fish 3.2.0 was tested with the exact released binary. `fish_add_path -P -p -m` returned success but left `PATH` unchanged because it set a function-local variable. The generated `fish_add_path -g -P -p -m` form changed `PATH` correctly.
- Fish 3.2.0 passed startup PATH setup, `govman use`, exact prerelease activation, project auto-switch, default restore, and PATH ordering; `fish_user_paths` remained empty after activation.
- Fish 3.3.1 and 4.9.3 passed startup PATH setup, `govman use`, project auto-switch, and PATH ordering. `fish_user_paths` remained empty after activation.
- Fish 4.9.3 also passed a live interactive test: startup selected the default toolchain, `use 1.20` switched to 1.20.14, entering a project auto-switched, and leaving the project restored the default.

### Caveats and gaps

- Fish 3.0/3.1 are not supported by the shipped integration; the generated configuration fails because `fish_add_path` is unavailable.
- Fish 2.x is unsupported.

## Bash

### Current behavior

The generated configuration uses `[[ ... =~ ... ]]` for version validation and `PROMPT_COMMAND` for directory-change detection.

On Git Bash/MSYS, the hook converts both the active `go` path and the install root through `cygpath -u` before comparing them, because Git Bash reports POSIX paths while the install root may be a Windows path.

### Evidence

- The Bash `CHANGES` file records the `[[ ... =~ ... ]]` operator as a Bash 3.0 addition.
- Bash 3.2.39 passed `bash -n`, startup PATH setup, version-validation regex checks, `PROMPT_COMMAND` hook installation, and wrapper `govman use`.
- Bash 5.3.20 passed the same checks.
- Apple's `bash` source tree identifies the macOS system shell as `3.2.57`; that exact binary was not executed in this verification.

### Caveats and gaps

- macOS login shells read `~/.bash_profile`, `~/.bash_login`, or `~/.profile`, not `~/.bashrc`. `BashShell.ConfigFile()` prefers `~/.bashrc` when it exists, so macOS users may need to source `~/.bashrc` from `~/.bash_profile`.
- Git Bash on Windows is covered by the Windows CI job rather than the manual runtime matrix above. The generated hook normalizes MSYS paths with `cygpath -u`; without that conversion, `command -v go` (`/c/...`) never matched a Windows install root (`C:\...`).
- Bash 2.x is unsupported.

## Zsh

### Current behavior

The generated configuration uses `add-zsh-hook` and `chpwd_functions` for directory-change auto-switching.

### Evidence

- Zsh 5.9.2 passed startup PATH setup, wrapper `govman use`, and the `chpwd_functions` hook test.
- No Zsh release older than 5.9.2 was executed.

### Caveats and gaps

- Only Zsh 5.9.2 was runtime-verified. No other 5.x release and no 4.x release was executed.

## PowerShell

### Current behavior

The generated profile uses PowerShell syntax that is available in Windows PowerShell 5.1, including `*>` redirection and `Get-Content -Raw`, both introduced in PowerShell 3.0.

### Evidence

- PowerShell 7.6.9 parsed the fixed generated profile successfully.
- PSScriptAnalyzer 1.24.0 with `PSUseCompatibleSyntax` targeting 5.1 reported no syntax findings. It reported only style warnings such as `PSAvoidUsingWriteHost` and `PSAvoidGlobalVars`.
- Windows PowerShell 5.1 itself was not available for runtime testing.

### Fixed profile parse error

Releases before this fix generated this warning line:

```powershell
Write-Warning "Invalid version format in $projectFile: $requiredVersion"
```

PowerShell parses `$projectFile:` as a drive-qualified variable and refuses to load the profile. The generated line is now:

```powershell
Write-Warning "Invalid version format in ${projectFile}: $requiredVersion"
```

The fix is in `internal/shell/shell.go`. Existing PowerShell integrations must be regenerated to pick it up:

```powershell
govman init --force --shell powershell
. $PROFILE
```

### Caveats and gaps

- The profile is parse-verified on PowerShell 7.6.9 and syntax-checked for 5.1, but not runtime-tested on a 5.1 installation.
- `PowerShell.ConfigFile()` hardcodes `Documents\PowerShell\...` or `Documents\WindowsPowerShell\...` instead of querying `$PROFILE`. Microsoft documents `$PROFILE` as authoritative, and the Documents folder can be redirected or localized.
- `Detect()` prefers `pwsh` over `powershell`. With both installed, a Windows PowerShell 5.1 user may receive the PowerShell 7 profile instead of the 5.1 profile.
- PowerShell integration is Windows-only in practice. On Linux and macOS, `ConfigFile()` writes a Windows-style Documents path and `PathCommand()` uses `;`, so PowerShell Core on those platforms is not supported.

## Command Prompt (cmd)

### Current behavior

`govman init --shell cmd` creates a `govman.cmd` wrapper. The wrapper supports manual `govman use` and `govman refresh`; it does not auto-switch when the current directory changes.

### Evidence

- No Windows runtime was available. The wrapper was reviewed statically only.
- Microsoft documents `ver` as the operating-system version, not a cmd.exe version. Command Prompt does not have an independent version to detect.
- The release is built with Go 1.26.x. Go 1.21 and later require Windows 10 or Windows Server 2016 or newer, so Windows 7 and 8.1 cannot run the shipped binary.

### Caveats and gaps

- Windows 10 / Server 2016+ is the documented floor, inherited from the Go runtime, not from cmd.exe.
- Command Prompt has no directory-change auto-switch. Use PowerShell or a POSIX shell for that feature.

## Verification log

| Date | Shell / runtime | What ran | Result |
|---|---|---|---|
| 2026-11-11 | Fish 3.2.0 | Exact released binary: startup, wrapper `use`, prerelease activation, project auto-switch, default restore, PATH order, `fish_user_paths` | Pass with `-g -P -p -m`; `-P -p -m` alone left PATH unchanged |
| 2026-11-11 | Fish 4.9.3 | Re-ran startup, wrapper `use`, project auto-switch, PATH order, `fish_user_paths` | Pass |
| 2026-11-10 | Fish 4.9.3 | Startup, `govman use`, project auto-switch, PATH order, `fish_user_paths` | Pass |
| 2026-11-10 | Fish 3.3.1 | Startup, wrapper `use`, PATH order, `fish_user_paths` | Pass |
| 2026-11-10 | Fish 3.0.2 | Generated configuration without a fallback | Fail because `fish_add_path` is unavailable |
| 2026-11-10 | Bash 3.2.39 | `bash -n`, startup, regex checks, `PROMPT_COMMAND`, wrapper `use` | Pass |
| 2026-11-10 | Bash 5.3.20 | Same suite | Pass |
| 2026-11-10 | Zsh 5.9.2 | Startup, wrapper `use`, `chpwd_functions` hook | Pass |
| 2026-11-10 | PowerShell 7.6.9 | Parser on the pre-fix generated profile | Fail: `InvalidVariableReferenceWithDrive` at line 106 |
| 2026-11-10 | PowerShell 7.6.9 | Parser on the `${projectFile}:` profile | Pass |
| 2026-11-10 | PSScriptAnalyzer 1.24.0 | `PSUseCompatibleSyntax` targeting 5.1 | No syntax findings; style warnings only |
| 2026-11-11 | ShellCheck 0.11.0 | Generated Bash block | Warnings only (`SC2155`, `SC2016`, `SC2181`); no syntax errors |
| 2026-11-10 | cmd / Windows | Static review | No native Windows runtime; partial Wine runtime recorded above |
| 2026-11-11 | Bash 3.2.57 | Compiled the exact GNU 3.2.57 release on Linux; startup, wrapper `use`, `latest`/`stable` alias, prerelease, `default` restore | Pass (not a macOS runtime) |
| 2026-11-11 | Windows amd64 via Wine 11.21 | `govman.exe --version`, `init --shell cmd`, `install latest`, `list`, `info default`, active/default uninstall guard, `go.exe version` | Pass for the binary and Go toolchain; cmd wrapper PATH application not verifiable because Wine's `findstr` lacks `/b` and `cmd` cannot run PowerShell output |
| 2026-11-11 | PowerShell 7.4.22 / 7.7.0 via Wine 11.21 | Portable win-x64 builds attempted | PowerShell exited before executing a command; no runtime evidence |
| 2026-11-10 | Bash 3.2.57 (macOS) | Not executed | Identified from Apple's source only; the GNU 3.2.57 binary above is a Linux runtime proxy |
| 2026-11-10 | Windows PowerShell 5.1 | Not executed | No native runtime; Wine's PowerShell stub and portable PowerShell 7 did not execute commands |

Verification limits:

- ShellCheck 0.11.0 was run on the generated Bash block; it reported style and warning findings (`SC2155`, `SC2016`, `SC2181`) but no syntax errors. Bash validation also used `bash -n` plus runtime execution.
- Docker was not available, so container-based shell validation was not run.
- The exact Fish 3.2.0 released binary was run; see the verification log above.
- The exact macOS Bash 3.2.57 binary was not available. The same GNU 3.2.57 source was compiled and run on Linux as a runtime proxy.
- Wine 11.21 ran the windows/amd64 binary successfully for version, installation, listing, info, uninstall guards, and `go.exe version`. Wine's `findstr` does not implement `/b`, and its `cmd` cannot apply PowerShell output, so the cmd wrapper's PATH application and the PowerShell profile were not validated. Native Windows remains the authoritative target.

## Official sources

| Topic | Source | What it establishes |
|---|---|---|
| Fish 3.2 `fish_add_path` | <https://fishshell.com/docs/3.2/cmds/fish_add_path.html> | `-g/--global`, `-P/--path`, and `-m/--move` exist in Fish 3.2 |
| Fish 3.2.0 source | <https://raw.githubusercontent.com/fish-shell/fish-shell/3.2.0/share/functions/fish_add_path.fish> | The 3.2.0 tag contains both options; runtime testing showed `-P` alone only sets a function-local PATH |
| Fish 3.0 commands | <https://fishshell.com/docs/3.0/commands.html> | `string trim` and `function --on-variable` exist in Fish 3.0 |
| Fish 3.0 variables | <https://fishshell.com/docs/3.0/index.html> | `$version` and `FISH_VERSION` are documented |
| Bash changes | <https://tiswww.case.edu/php/chet/bash/CHANGES> | `[[ ... =~ ... ]]` was added in Bash 3.0 |
| Bash startup files | <https://www.gnu.org/software/bash/manual/html_node/Bash-Startup-Files.html> | Login shells read `.bash_profile`, `.bash_login`, or `.profile`, not `.bashrc` |
| Apple Bash version | <https://raw.githubusercontent.com/apple-oss-distributions/bash/main/version.h> | Apple's tree identifies Bash 3.2.57 |
| Windows PowerShell 5.1 | <https://learn.microsoft.com/en-us/powershell/scripting/windows-powershell/overview?view=powershell-5.1> | 5.1 is the latest Windows PowerShell version |
| PowerShell profiles | <https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_profiles?view=powershell-5.1> | `$PROFILE` is the authoritative profile path |
| PowerShell redirection | <https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.core/about/about_redirection?view=powershell-5.1> | `*>` is available from PowerShell 3.0 |
| PowerShell `Get-Content` | <https://learn.microsoft.com/en-us/powershell/module/microsoft.powershell.management/get-content?view=powershell-5.1> | `-Raw` is available from PowerShell 3.0 |
| cmd `ver` | <https://learn.microsoft.com/en-us/windows-server/administration/windows-commands/ver> | `ver` reports the OS version, not a cmd.exe version |
| Go 1.21 release notes | <https://go.dev/doc/go1.21> | Go 1.21 requires Windows 10 / Server 2016 or newer |
| Go minimum requirements | <https://go.dev/wiki/MinimumRequirements> | Go 1.25 and 1.26 require macOS 12 Monterey or newer |

## Hard compatibility floors

A shell version is not the only compatibility axis, and several hard floors cannot be crossed by changing generated scripts:

- Fish 2.x lacks the `fish_add_path` behavior the generated integration relies on.
- Bash 2.x lacks `[[ ... =~ ... ]]`.
- PowerShell versions older than 5.1 are outside the Windows PowerShell line. The generated profile uses features introduced in PowerShell 3.0, but 3.0 and 4.0 were not tested.
- Windows 7 and 8.1 cannot run binaries built with Go 1.21 or newer.
- macOS versions older than 12 cannot run binaries built with Go 1.25 or 1.26.
- Command Prompt is tied to the Windows release; it has no independent version.

These floors come from shell features or the Go runtime. Versions outside the tested matrix have no verification evidence on this page.
