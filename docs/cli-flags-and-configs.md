# CLI Flags and Config Mapping

This document explains each CLI flag, its equivalent `config.toml` field, what it does, and examples with output snippets.

## Table of contents

- [reposcan command](#reposcan-flags-overview)
- [configs](#config-only)
- [sub commands](#sub-commands)
  - [update](#update)


## reposcan

```sh
reposcan [flags]
```

### flags

below are all available flags

- `-r, --root PATH` (repeatable)
  - Config: `roots = ["/path1", "/path2"]`
  - Description: Directories to scan for Git and jj repositories. Repeats to add multiple roots. Defaults to the user's home directory if unset. A leading `~` and environment variables written as `$VAR` or `${VAR}` are expanded. For Windows config values, use paths such as `~/Code` or `${USERPROFILE}/Code`; `%USERPROFILE%` is expanded only by Command Prompt, not by reposcan. On Windows, standard drive paths (such as `C:\Users\username\Code` or `D:\projects`) and both `/` and `\` separators are supported.
  - Example:
    - CLI: `reposcan -r ~/Code -r ~/work` (or in PowerShell: `reposcan -r C:\Users\username\Code`)
    - TOML:
      ```toml
      roots = ["~/Code", "~/work"]
      # On Windows:
      # roots = ["C:/Users/username/Code", "D:/projects"]
      ```

- `-d, --dirIgnore GLOB` (repeatable)
  - Config: `dirIgnore = ["**/node_modules/**", "/vendor/**"]`
  - Description: Glob patterns to skip while walking directories. Supports doublestar patterns. A pattern starting with `/` is relative to each root (`/vendor/**` skips `<root>/vendor`). A pattern starting with `~/` is a path in your home directory (`~/Library/**`).
  - Example:
    - CLI: `reposcan -d "**/node_modules/**" -d "/vendor/**"`
    - TOML:
      ```toml
      dirIgnore = ["**/node_modules/**", "/vendor/**"]
      ```

- `-f, --filter TYPE`
  - Config: `only = "dirty" | "all" | "uncommitted" | "unpushed" | "unpulled" | "stash"`
  - Description: Filter which repositories to include in the report.
    - `dirty`: any of uncommitted files, ahead, or behind (and stashes when `countStashAsDirty = true`).
    - `uncommitted`: only repos with uncommitted files.
    - `unpushed`: only repos with commits ahead of upstream.
    - `unpulled`: only repos with commits behind upstream.
    - `stash`: only repos with stash entries (independent of `countStashAsDirty`).
    - `all`: all repos discovered.
  - jj note: `unpushed` uses outgoing commits for tracked bookmarks. `unpulled` uses incoming commits inferred from already-fetched remote bookmark state.
  - Examples:
    - `reposcan --filter dirty`
    - `reposcan --filter uncommitted`
    - `reposcan --filter unpushed`
    - `reposcan --filter unpulled`
    - `reposcan --filter stash`

- `--stale-days N`
  - Config: `staleDays = 7` (default `0` = disabled)
  - Description: Only show repositories with no local activity for at least `N` days. Composes with `--filter`, so you can surface the repos you forgot about instead of the ones you are actively working on.
    - Last activity is the newest of: the modification time of any uncommitted file, the HEAD commit date, and the newest stash date.
    - For jj repositories it is the newest of: the modification time of any file changed in the working-copy commit (`@`), and the committer date of its parent (`@-`). jj has no stash.
    - Applies to every filter except `unpulled` (behind-upstream is driven by remote activity, not yours); with `unpulled` it is ignored and a config warning is logged.
    - Repositories whose last activity cannot be determined are always kept, so the filter never hides a repo it cannot date.
    - When enabled, JSON entries include a `lastActivity` timestamp. It is omitted when the flag is `0`.
  - Examples:
    - `reposcan --filter uncommitted --stale-days 7`: uncommitted changes untouched for a week.
    - `reposcan --filter unpushed --stale-days 14`: commits you've been sitting on for two weeks.
    - `reposcan --stale-days 30 -o json`: dirty repos (default filter) idle for a month, as JSON for scripts.

- `-o, --output TYPE`
  - Config: `output.type = "json" | "interactive" | "none"` (`table` in an older config file is still accepted and treated as `interactive`)
  - Description: Select how results are printed to stdout.
    - `table` (CLI): plain-text table with one row per repository.
    - `interactive`: human-friendly table + details with keymaps actions. Requires a terminal. When stdout is not a terminal, the default and a config `interactive` value fall back to `table`; an explicit `-o interactive` exits with an error suggesting `-o json` or `-o table`, and a config that still says `type = "table"` keeps the TUI it has always opened.
    - `json`: machine-readable JSON object.
    - `none`: print nothing to stdout.
  - Example: `reposcan -o json` or `reposcan -o table | less`
  - JSON note: repository entries include `vcsType`. jj entries currently expose outgoing commits in `remoteStatus[].outgoingCommits`; incoming commit details are used for the behind count but are not exposed directly.

- `--json-output-path DIR`
  - Config: `output.jsonPath = "/path/to/reports"`
  - Description: Write a timestamped JSON report file to the directory. Folders are created if missing.
  - Example: `reposcan --json-output-path ./output-samples`

- `-w, --max-workers N`
  - Config: `maxWorkers = 16`
  - Description: Concurrency for VCS state checks when scanning many repos. Must be at least `1`; `0` or a negative value is an error and nothing is scanned.
  - Example: `reposcan -w 16`

- `--debug true/false`
  - Config: `debug = true/false`
  - Description: Enable/disable logging mode. Log file will be in `~/.config/reposcan/logs/`
  - Example: `--debug=false` or `--debug` same as `--debug=true`

- `--no-telemetry true/false`
  - Config: `no-telemetry = true/false`
  - Description: Enable/disable sending telemetry data
  - Example: `--no-telemetry=true` or `--no-telemetry`



## Config Only

List of configs that does not have equivilant cli-flag

- `countStashAsDirty` (config only, no CLI flag)
  - Config: `countStashAsDirty = false` (default)
  - Description: When `true`, repositories whose only local state is stashed work
    are treated as dirty for `--filter dirty` and the dirty total. The
    `--filter stash` value is unaffected by this setting.


## Sub-commands

### update

Checks if a newer version of reposcan is available on GitHub and installs it automatically.

```sh
reposcan update [flags]
```

#### flags

- `-a`, `--alias` NAME
  - Description: Binary name to use when installing the update. Only needed if you originally installed reposcan under a custom name via ALIAS=.
  - Default: reposcan
  - Example: reposcan update --alias rs