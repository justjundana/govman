# FAQ

## General

### What is govman?

govman installs and switches multiple Go toolchains in user-owned directories. It supports Linux, macOS, and Windows without administrator privileges for the default layout.

### Where is data stored?

Defaults are under `~/.govman` or `%USERPROFILE%\.govman`. Explicit config, install, cache, and shell-profile paths may be elsewhere.

### Does govman collect telemetry?

No. Network requests are limited to configured release metadata/download endpoints and explicit self-update checks.

## Versions

### What does `latest` mean?

For installation, it means the newest stable release returned by the configured Go release API. Pre-releases require an exact version or an unstable wildcard operation.

When resolving against installed versions (`govman use`, `govman uninstall`, project-local auto-switch), `latest` and `stable` also select only stable releases. If only prereleases are installed, these aliases do not resolve.

### What happens when the release API returns an unsupported entry?

Legacy or malformed entries such as `go1` are skipped. Lookups still succeed as long as at least one valid release remains; an entirely invalid response is reported as an error.

### What is the difference between partial and full versions?

`1.25` is flexible and selects the highest matching patch. `1.25.4` and prereleases such as `1.26rc1` are exact pins and are never substituted with another patch.

### How do I protect a version from `prune`?

Make it active, set it as default, or reference it from the current directory's `.govman-goversion`. `prune` keeps all three categories. Project values such as `latest`, `stable`, and partial `major.minor` are resolved against installed versions before pruning, so the concrete version that auto-switch would select is protected.

## Shell integration

### Why did `govman use` not change my current shell?

A child process cannot mutate its parent environment. Run `govman init`, reload the shell config, and use the generated wrapper. For a non-interactive POSIX shell:

```bash
eval "$(govman use 1.25.4)"
```

With Fish, after upgrading govman, regenerate the integration and start a new shell so the old wrapper is replaced:

```fish
govman init --force --shell fish
exec fish
```

When the generated wrapper is active, it captures the output and applies the PATH command itself, so govman suppresses the informational `eval` hint. The hint is still printed when the binary is invoked directly in a terminal without the wrapper.

### Does `govman use` change `fish_user_paths`?

No. Fish activation is session-scoped. govman emits `fish_add_path -g -P -p -m` for the selected toolchain, which changes the current `PATH`, keeps the entry out of the universal `fish_user_paths` variable, moves an existing directory to the front, and works on Fish 3.2.0 (`-P` alone only changed a function-local `PATH` there). The startup block uses the same flags for `~/.govman/bin`, so the managed default stays ahead of stale Go paths without permanently accumulating version directories.

### Where is `.govman-goversion` searched?

The generated integration and `refresh` read the configured project filename in the current directory. They do not walk parent directories in v1.3.4.

### Which shells auto-switch?

Bash, Zsh, Fish, and PowerShell generate directory-change hooks. Command Prompt supports manual `use` through its wrapper but does not auto-switch on directory changes.

### Does govman detect my shell version?

No. `govman init` detects the shell type (Bash, Zsh, Fish, PowerShell, or cmd), not its version. It does not compare `BASH_VERSION`, `FISH_VERSION`, or `$PSVersionTable`. Compatibility is a documented matrix: Bash 3.2+, Zsh 5.x, Fish 3.2+, PowerShell 5.1+ with caveats, and Command Prompt on Windows 10 / Server 2016+. See [Shell Compatibility](shell-compatibility.md).

### Which PowerShell profile does govman modify?

govman writes `Microsoft.PowerShell_profile.ps1` under `Documents\PowerShell` when `pwsh` is found, or under `Documents\WindowsPowerShell` otherwise. `$PROFILE` is authoritative. If both PowerShell 7 and Windows PowerShell 5.1 are installed, govman currently prefers the PowerShell 7 profile; see the caveats in [Shell Compatibility](shell-compatibility.md).

### How do I leave a project version?

With shell integration loaded, leaving a directory that activated a project version restores the configured default. `govman refresh` manually re-evaluates the current directory.

## Downloads

### Are downloads verified?

Yes. Go archives require matching filename, size, platform, and SHA-256 metadata. govman installer/self-update binaries require an exact entry in release `checksums.txt` and must report the target version.

### Are downloads parallel?

No. They are sequential in v1.3.4. `download.parallel` and `download.max_connections` remain in the config only for compatibility.

### Can an interrupted download resume?

Yes, when the server returns a valid byte range consistent with expected metadata. Otherwise govman restarts safely or reports an error.

### Does govman have an offline mode?

No supported offline or air-gapped workflow is provided. A valid cache hit can avoid retransferring an archive, but version resolution may still require the configured API.

### Does `mirror.enabled` reroute downloads?

No. `mirror.*` is reserved/no-op in v1.3.4. Organizations with a controlled compatible source must configure `go_releases.api_url` and `go_releases.download_url` explicitly.

### How do proxies work?

Use standard `HTTP_PROXY`, `HTTPS_PROXY`, and `NO_PROXY` environment variables.

## Troubleshooting

### `go` or `gofmt` is not found

1. Run `govman init --force`.
2. Reload the shell profile shown by the command.
3. Install a version and set it as default.
4. Verify that the selected toolchain `bin` directory precedes other Go paths.

```bash
govman install latest
govman use latest --default
command -v go
command -v gofmt
```

### A checksum failed

Do not bypass it. Run `govman clean`, retry, and inspect configured endpoints/proxies. Repeated mismatches should be reported with verbose output.

### Can I uninstall the active/default/local version?

Not until the reference is changed. Activate another default, leave or update the project file, then uninstall. The configured default is protected even if its activation symlink is missing; `govman uninstall default` refuses that version rather than removing it.

### How do I reclaim space?

`govman clean` removes cached archives. `govman prune` removes unused toolchains. `govman uninstall <version>` removes a specific unprotected toolchain.

## Updates and compatibility

### How do I update govman?

```bash
govman selfupdate --check
govman selfupdate
```

Development builds do not self-update. The update refuses automatic downgrade and requires checksum/version validation.

### Will v1.3.4 read my v1.3.3 config?

Yes. Reserved fields remain accepted, installed toolchain directory names remain compatible, and existing project files/shell marker blocks are migrated in place.

### Will v1.3.5 read my pre-v1.3.4 config?

Yes. Config files written by older releases used key names without underscores (for example `maxconnections` or `autodetect`). On the first load, govman rewrites those legacy keys to the current snake_case names automatically and keeps the original contents as `config.yaml.migrated.bak`, so no manual editing is required.

### Is `GOVMAN_HOME` supported?

No. Use `install_dir`, `cache_dir`, and `--config`.

## Help

Open a GitHub issue for non-sensitive bugs with the govman version, operating system, shell, config fields relevant to the problem, complete error, and reproduction steps. Use a private security advisory for vulnerabilities.
