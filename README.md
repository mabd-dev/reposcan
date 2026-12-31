# RepoScan

`reposcan` is a simple command-line tool written in Go that scans your filesystem for Git and jj repositories and reports their status.  
It helps you quickly find:

- Repositories with **uncommitted files**  
- Repositories with **unpushed commits** (ahead of upstream)  
- Repositories with **unpulled changes** (behind upstream)

It outputs results in both **human-friendly tables** and **machine-friendly JSON**, so you can use it interactively or integrate with scripts and future UIs.


🖼 Demo



https://github.com/user-attachments/assets/1c8370c6-3b94-4490-bc96-fc179ef14f1d




---

## ✨ Use cases

- **Daily cleanup**: See which projects have dirty working trees before switching tasks.
- **Context switch**: Know which repos still have unpushed commits before you leave for the day.
- **Housekeeping**: Find old repos you forgot to commit/push.
- **Automation**: Export JSON reports to integrate with dashboards or other tools.

---

## 📦 Installation

### Install script (recommended)

The easiest way to install `reposcan`. Detects your OS and architecture automatically and installs the latest release binary into a directory on your `$PATH`:

```sh
curl -fsSL https://raw.githubusercontent.com/mabd-dev/reposcan/main/install.sh | sh
```

Supports **linux/amd64**, **darwin/amd64**, and **darwin/arm64**.


#### Install environment variables

| env vars | Required | Default | Description |
|---|---|---|---|
| `VERSION` | false | latest | download a specific version |
| `ALIAS` | false | reposcan | specify binary name |

```sh
# with version
curl -fsSL https://raw.githubusercontent.com/mabd-dev/reposcan/main/install.sh | VERSION=<x.y.x> sh

# with alias
curl -fsSL https://raw.githubusercontent.com/mabd-dev/reposcan/main/install.sh | ALIAS=reposcan sh

# with both
curl -fsSL https://raw.githubusercontent.com/mabd-dev/reposcan/main/install.sh | VERSION=<x.y.z> ALIAS=reposcan sh
```


#### Migrating from `go install`

If you previously installed reposcan via `go install`, the binary lives in `$GOPATH/bin` (usually `~/go/bin/reposcan`). The curl installer puts the binary in a different location, so both can coexist silently — meaning the old one may take precedence in your `$PATH`.

To avoid this, remove the old binary first:

```sh
rm "$(which reposcan)"
```

Then install using the curl installer:

```sh
curl -fsSL https://raw.githubusercontent.com/mabd-dev/reposcan/main/install.sh | sh
```

### From source
```sh
git clone https://github.com/mabd-dev/reposcan.git
cd reposcan
go build -o reposcan .
```

### Windows installation

#### Option 1: Pre-built binary (Recommended)

Download the latest `reposcan-<version>-windows-amd64.exe` binary directly from the [Releases](https://github.com/mabd-dev/reposcan/releases) page. Rename it to `reposcan.exe` and place it in a folder in your `PATH` (such as `%USERPROFILE%\bin` or `C:\tools\bin`).

#### Option 2: Via `go install`

If you have Go installed on Windows:

```powershell
go install github.com/mabd-dev/reposcan@latest
```

Make sure your Go binaries folder (`%USERPROFILE%\go\bin` or `$env:GOPATH\bin`) is included in your system `PATH`.

#### Option 2: Build from source

In PowerShell or Command Prompt:

```powershell
git clone https://github.com/mabd-dev/reposcan.git
cd reposcan
go build -o reposcan.exe .
```

Move `reposcan.exe` to a folder in your `PATH` (such as `C:\Windows` or a custom tools folder like `C:\tools\bin`).

#### Shell differences on Windows

- **PowerShell**:
  ```powershell
  # Scan your user profile
  reposcan -r $HOME

  # Scan multiple drives or directories
  reposcan -r C:\Users\username\Code -r D:\Projects
  ```
- **Command Prompt (cmd.exe)**:
  ```cmd
  reposcan -r "%USERPROFILE%"
  ```
- **Git Bash**:
  ```bash
  reposcan -r ~
  ```


## 🚀 Usage
Scan your home directory
```sh
reposcan -r $HOME
```

Multiple roots
```sh
reposcan -r ~/Code -r ~/work
```

In the interactive table, the **Repo** column shows the local folder name.
If you clone `up.git` into `g-ahead` and `g-behind`, the rows read
`g-ahead (up)` and `g-behind (up)`. Press `/` to filter by repository name,
branch or any part of the local path. The JSON `repo` field stays `up`.

Common flags
```sh
-d, --dirIgnore stringArray     # Glob patterns to ignore during scan (repeatable)
-f, --filter string             # Repository filter: all|dirty|uncommitted|unpushed|unpulled|stash
-h, --help                      # help for reposcan
    --json-output-path string   # Write scan report JSON files to this directory (optional)
-w, --max-workers int           # Number of concurrent git checks
-o, --output string             # Output format: json|interactive|none
    --stale-days int            # Only show repos with no local activity for at least N days (0 = disabled)
-r, --root stringArray          # Root directory to scan (repeatable)
  , --debug                     # Enable/Disable debug mode
```

Only the repos you forgot about (dirty, but untouched for a week)
```sh
reposcan --stale-days 7
reposcan -f unpushed --stale-days 14
```

Help
```sh
reposcan --help
```

More details on flags and config mapping can be found in [docs/cli-flags-and-configs.md](docs/cli-flags-and-configs.md).

## VCS support

RepoScan currently discovers and reports on:

- Git repositories with a `.git` directory or worktree-style `.git` file.
- jj repositories with a `.jj` directory.

Reports include a `vcsType` field so JSON consumers and table users can distinguish Git and jj repositories.
For jj repositories, RepoScan collects read-only state: repository name, current bookmark/change display,
uncommitted file summaries, and ahead/behind counts per remote.
Counts compare with the bookmark of the same name on each remote, the way Git compares `HEAD` with `<remote>/<branch>`.
Ahead counts commits up to the working copy's parent `@-`, since edits in `@` show as uncommitted files.
Behind counts remote commits not already in `@`, so pushing `@` itself reads as in sync.
Tracking does not matter, and a remote without the bookmark shows `x`.

Current jj limitations:

- TUI fetch, push, and pull keybindings are not active.
- jj fetch has a command wrapper but is not exposed through TUI actions yet.
- jj push and pull behavior is not enabled until per-operation semantics are defined.
- jj ahead/behind uses already-fetched remote bookmark state; RepoScan does not fetch.
- When no bookmark sits below `@` and RepoScan cannot tell which tracked bookmark moved past it, it shows the change ID and `x`.
- If another bookmark, such as `main`, sits below `@` when a fetch moves a tracked bookmark past `@`,
  RepoScan shows that bookmark and compares with its remote copy.
- Editing `@` after pushing it rewrites `@`, so the remote bookmark still points at the old version.
  RepoScan then shows 1 behind, and the edits as uncommitted files.
- JSON reports do not expose incoming commit details directly.
- TUI details show shared repository status fields, with limited jj-specific metadata.

## ⚙️ Configuration
By default, `reposcan` looks for a config file in: 

- **Linux / macOS**: `~/.config/reposcan/config.toml`
- **Windows**: `%USERPROFILE%\.config\reposcan\config.toml` (e.g. `C:\Users\<username>\.config\reposcan\config.toml` or `$HOME\.config\reposcan\config.toml` in PowerShell)

```sh
~/.config/reposcan/config.toml
```

Example
```toml
version = 1
debug = false

# directories to search for git repos inside
roots = ["~/Code", "~/work"]

only = "dirty"

# Count repos whose only local state is stashed work as dirty (default false).
# Only affects `only = "dirty"`; `only = "stash"` is unaffected.
countStashAsDirty = false

# Only show repos with no local activity for at least N days (default 0 = disabled).
# Ignored with only = "unpulled".
staleDays = 0

# Skip these directories (glob patterns)
dirIgnore = [
  "/node_modules/",
  "/.cache/",
  "/.local/"
]


[output]
type = "interactive"
jsonPath = "/somewhere/nice"

[tui]
# Show the "VCS" column in the interactive table (default true).
# Set to false to hide it, e.g. if you only use git.
showVCS = true


```
> You can still override everything via CLI flags.

check [sample/config.toml](sample/config.toml) for detailed configuration with examples


### Config lookup order
1. Load default values
1. Config in `~/.config/reposcan/config.toml` (if exists)
2. Cli flags (if exists)
Each step overrides the one before it

## Telemetry

reposcan collects anonymous usage data to help understand how the tool is used and improve it over time.
You'll see a one-time notice about this on first run.

What is collected:
- `os` — operating system (linux, windows, darwin)
- `arch` — device cpu architecture 
- `tool-version` — tool version being used
- `ci` — whether the tool is running in a CI environment

and other tool specific cli-flags like `filter`, `output_format`, `repo_count`

Nothing personal is collected — no usernames, tokens, or file paths.
Builds with a project token send events to [Mixpanel](https://mixpanel.com/home/). Builds without a token, including a plain `go build` or `go install`, discard events. With `--debug`, events are printed locally to stderr instead of being sent.


### Disable telemetry

Add `--no-telemetry` when running the command. Or in `~/.config/reposcan/config.toml` add `no-telemetry = true` at the top of the file (check [sample.toml](sample/config.toml))


## 🤝 Contributing
PRs, bug reports, and feature requests are welcome.

Before cutting a release, run the end-to-end smoke test:

```sh
./scripts/smoke-test.sh
```
