# AGENTS.md

This file provides guidance to AI coding agents working with this repository.

## Project Overview

RepoScan is a Go CLI tool that scans filesystems for Git repositories and reports their status (uncommitted files, unpushed/unpulled commits). It provides multiple output formats: interactive TUI (using Bubble Tea), JSON, and can write reports to disk.

## Build & Test Commands

### Building
```bash
# Build the main binary
go build -o reposcan .

# Install
curl -fsSL https://raw.githubusercontent.com/mabd-dev/reposcan/main/install.sh | sh

# VERSION: is optional with default value='latest'
# ALIAS: is optional with default value='reposcan'
curl -fsSL https://raw.githubusercontent.com/mabd-dev/reposcan/main/install.sh | VERSION=v1.3.8 ALIAS=reposcan sh 
```

### Testing
```bash
# Run all tests
go test ./...

# Run tests for a specific package
go test ./internal/config
go test ./internal/scan

# Run tests with verbose output
go test -v ./...

# Run a specific test
go test -v -run TestName ./path/to/package
```

### End-to-end smoke test
```bash
# Builds the binary, creates throwaway git/jj fixture repos in a temp dir,
# runs reposcan against them and asserts on the JSON output. Exit 0 = all pass.
./scripts/smoke-test.sh

# Test a downloaded release binary instead of building from source
REPOSCAN_BIN=/path/to/reposcan ./scripts/smoke-test.sh

# Keep the fixtures for manual TUI checks
KEEP_FIXTURES=1 ./scripts/smoke-test.sh
```

The script does not cover the interactive TUI: before a release, also launch
`reposcan` and check the TUI by hand (navigation, themes, and the repo actions).

### Running
```bash
# Run with default settings (scans $HOME)
go run .

# Run with custom root
go run . -r ~/Code

# Run with specific output format
go run . -o interactive
go run . -o json
```

## Changing Behavior

- Before implementing, list every observable behavior change (CLI output, report
  fields or paths, which roots or ignore patterns match, config meaning) as
  old → new, and mark anything that is not backward compatible. Get approval
  for those before writing code.
- Before changing shared code (path handling, ignore matching, config loading),
  list what currently works through it and check each case on `main` and on the
  branch. If a case has no test, add one before changing the code.
- Review comments: reproduce on `main` first. A bug that already exists on
  `main` goes to a new issue unless the maintainer asks to fix it in the PR.
  Fixing a review comment must not widen the PR's scope.

## Architecture

### Core Flow
1. **Configuration Loading** (`internal/config`): Loads defaults → reads `~/.config/reposcan/config.toml` → applies CLI flags (in that order of precedence)
2. **Repository Discovery** (`internal/scan`): Walks filesystem from root directories, applying `dirIgnore` glob patterns, identifying git (`.git`) and jj (`.jj`) repositories; a directory with both is treated as jj
3. **VCS State Checking** (`internal/vcs`): Concurrently checks each repo using registered VCS providers to gather branch, uncommitted files, ahead/behind counts, and VCS-specific metadata
4. **Filtering** (`internal/scanGenerator.go`): Applies `OnlyFilter` (all/dirty/uncommitted/unpushed/unpulled/stash) to determine which repos to include in output
5. **Rendering** (`internal/render`): Outputs results in chosen format (stdout JSON, interactive TUI, no output, or JSON files via `--json-output-path`)

### Key Packages

- **`cmd/reposcan`**: CLI entry point, Cobra command setup, flag parsing, orchestration of the scan→filter→render pipeline
- **`internal/config`**: Configuration types, validation, defaults, TOML loading. The `Config` struct in `types.go` is the central configuration object
- **`internal/scan`**: Filesystem walking with `filepath.WalkDir`, directory ignore matching using `doublestar` globs, git repo detection
- **`internal/vcs`**: VCS provider registry (`Registry`), `Provider` interface for state checks, `ActionProvider` interface for TUI write operations (fetch/push/pull), and worker pool for parallel repo state checking across supported VCS types
- **`internal/vcs/git`**: Git provider implementation and Git command wrappers for state checks, push, pull, and fetch operations
- **`internal/vcs/jj`**: Jujutsu provider implementation for detecting and checking jj repositories. `commands.go` contains exported jj command wrappers and helpers; `jj.go` holds the `Provider` struct and `CheckRepoState` logic
- **`internal/render`**: Three render paths:
  - `stdout`: JSON report output, plus warning and error messages
  - `file`: Writes JSON reports to disk
  - `tui`: Interactive Bubble Tea interface with table, filtering, details panel, help popup, and git operations (push/pull/fetch)
- **`pkg/report`**: Public API types (`RepoState`, `ScanReport`) consumed by renderers and external tools
- **`internal/theme`**: Color schemes (base24 format) and lipgloss styles for TUI. `cmd/gen_schemes` generates theme definitions from YAML schemas

### Configuration Precedence
Values are merged in this order (later overrides earlier):
1. Defaults from `config.Defaults()`
2. TOML file at `~/.config/reposcan/config.toml`
3. CLI flags

### Concurrency Model
The `vcs.GetRepoStatesConcurrent` function uses a worker pool pattern:
- Creates buffered channels for jobs and results
- Spawns `maxWorkers` goroutines (default: 8)
- Each worker pulls discovered repositories from the jobs channel, resolves the matching VCS provider, and checks repo state via `vcs.CheckRepoState`, which also fills `LastActivity` when `ScanOptions.ComputeActivity` is set
- Results are collected, sorted by path, and returned

### TUI Architecture (`internal/render/tui`)
Built with Bubble Tea (Elm architecture):
- **Model**: Contains `repostable.Model` (the repos table), the repository header, repo details, theme switcher, alerts, filter input, and a focus stack
- **Startup**: `Render` takes no report. The model starts with `loading: true`, `Init` runs the scan in the background, and `generateReportResponse` fills the table. While loading, only `esc` and `ctrl+c` work. `Render` returns the last finished report, which `run` uses for telemetry and the JSON file, or `ErrScanCancelled` (exit code 1) if the first scan never finished. Tests replace `runProgram` to run `Render` without a terminal.
- **Focus Stack**: Input modes (repos table, filter text input, help popup, theme switcher) are `FocusState` values on `Model.focusStack`; `pushFocus`/`popFocus` in `focusModel.go` move between them, and `Update` routes keys on `currentFocus()`
- **Update Flow**: Messages route through focused model → update appropriate state → return new model + commands
- **View**: Composed vertically: header → body (table + optional filter/details) → footer (keybindings). The repository header uses the current model theme at render time and must receive each refreshed scan report alongside the table. Wrap the body before applying its height limit, and wrap the header and footer to terminal width before measuring their heights so the body leaves space for every footer line. Header regressions belong in production `Model.Update`/`Model.View` tests, not only component tests.
- **VCS Operations**: TUI dispatches fetch/push/pull through the `vcs.ActionProvider` interface via the `Registry`, making actions VCS-agnostic. Providers that don't implement `ActionProvider` (e.g., jj for push/pull) surface an "unsupported action" alert. Action results and repo refresh are handled through `vcsActionResultMsg` and `vcsRefreshRepoResultMsg` messages

## Important Implementation Notes

### Flag Defaults
Config-backed flags are registered with zero values, and `readFlags` applies only flags where `cmd.Flags().Changed(name)` is true.
- Do not register them with real defaults: `--help` would show values that the user's config overrides.
- Only the root command reads `config.toml`, and it validates once after flags are applied. See [docs/config-loading.md](docs/config-loading.md).

### TUI Preferences
State the user changes inside the TUI (e.g. the color scheme) is saved in `~/.config/reposcan/tui-prefs.toml` by `internal/render/tui/prefs`, not in `config.toml`.
- The TUI must never write `config.toml`: it would drop the user's comments and make that run's CLI flags permanent.
- Prefs errors are logged and defaults are used, they never stop the TUI. See [docs/tui-prefs.md](docs/tui-prefs.md).

### Git Detection
`scan.isGitRepo` checks for `.git` as either:
1. A directory (normal repos)
2. A file containing "gitdir:" (worktrees/submodules - partial support)

### Path Expansion
`utils.ExpandPath` expands a leading `~` (or `~/…`) to the home directory, then environment variables via `os.ExpandEnv`. It is applied to roots (in `config.Validate` and `scan.FindRepos`) and to `jsonPath` (in `config.Validate` and `file.WriteScanReport`, before the filename is joined, since `filepath.Join` would clean `~/..` or `$VAR/..` away). `utils.WriteToFile` writes paths as-is, so resolved paths such as the config file are never expanded; expand each user path exactly once. `FindRepos` passes the expanded roots to `NewIgnoreMatcher` so root-anchored `/…` patterns line up. dirIgnore patterns get no env expansion: only patterns starting with `~/` are expanded, and they are matched as absolute paths, not anchored to each root like `/…` patterns.

### Filtering Logic
The `filter` function in `internal/scanGenerator.go` applies `OnlyFilter` after all repos are discovered and checked. This means all git operations happen regardless of filter—filtering only affects output.

`StaleDays` (`--stale-days`) is applied after `OnlyFilter` by `staleFilter` in `internal/scanGenerator.go`. It is skipped for `OnlyUnpulled`, and repos with an unknown (zero) `LastActivity` are always kept. Activity is only computed when stale filtering is enabled: `internal.ScanOptions` sets `vcs.ScanOptions.ComputeActivity`, and `vcs.CheckRepoState` then calls `CheckRepoStateWithActivity` on providers implementing the optional `vcs.ActivityProvider` interface (git and jj). It runs in the same pass as the state check so providers can reuse its results; the git provider leaves activity unknown when `git status` fails, and the jj provider when `jj diff` or the `@-` date query fails. jj dates from `@-`, never `@` or the op log: every jj command snapshots the working copy, re-dating `@` and adding an operation at scan time. jj commands run with `cmd.Dir` set to the repo because jj prints file paths relative to the working directory. Use `vcs.CheckRepoState` rather than `Provider.CheckRepoState` directly so the TUI refresh path keeps `LastActivity`.

### Error Handling in Scan
`scan.FindRepos` collects warnings (e.g., permission denied) but continues walking. Warnings are included in `ScanReport.Warnings`.

### Git Command Wrapper
`git.RunGitCommand` uses `git -C <dir>` to run commands in a specific directory without changing the process's working directory. Stderr is discarded: a non-zero exit returns only the `exec` error, without stderr text. Stdout is returned.

## Testing Patterns

Tests use standard Go testing:
- Config validation tests in `internal/config/*_test.go`
- Flag parsing tests in `cmd/reposcan/*_test.go`
- Scan behavior tests in `internal/scan/scan_test.go`
- File render tests in `internal/render/file/file_test.go`
- jj provider tests in `internal/vcs/jj/jj_test.go` (require `jj` and `git` binaries — skipped when unavailable)
- jj scan integration tests in `internal/scanGenerator_jj_test.go` (end-to-end filter and JSON field tests)
- VCS registry tests in `internal/vcs/registry_test.go` (ActionProvider dispatch)
- Stale filtering tests: git activity in `internal/vcs/git/activity_test.go` (pins dates with `GIT_COMMITTER_DATE` and `os.Chtimes`), jj activity in `internal/vcs/jj/activity_test.go` (pins dates with `JJ_TIMESTAMP`), activity gating in `internal/vcs/check_test.go`, a single `git status` per repo in `internal/vcs/git/activity_status_count_test.go`, filter rules in `internal/filter_stale_test.go`, and end-to-end scans in `internal/scanGenerator_stale_test.go`
- TUI table/column tests in `internal/render/tui/repostable/ui_test.go`
- Stdout JSON and warning rendering tests in `internal/render/stdout/scanReport_test.go`

When writing tests, prefer table-driven tests for multiple scenarios.
