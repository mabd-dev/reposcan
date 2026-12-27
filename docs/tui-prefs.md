# TUI Preferences

`tui-prefs.toml` stores choices made inside the TUI, such as the selected color scheme, so they are kept between runs. `reposcan` creates and updates this file itself, so most users never need to open it.

## Prefs vs config

| | `config.toml` | `tui-prefs.toml` |
|---|---|---|
| Set by | You, by hand | The TUI, when you change something in it |
| CLI flags | Override it for one run | None |
| Written by `reposcan` | Only to create it when missing | To create it when missing, and on every change in the TUI |
| Used by | Every output format | `interactive` only |

## Location

The file is in the same directory as `config.toml`:

- **Linux / macOS**: `~/.config/reposcan/tui-prefs.toml`
- **Windows**: `%USERPROFILE%\.config\reposcan\tui-prefs.toml`

## Keys

- `version`
  - Description: Format of this file, so future versions of `reposcan` can migrate it. Do not change it.
  - Default: `1`
- `colorscheme`
  - Description: Color scheme of the TUI. Press `ctrl+t` in the TUI to change it.
  - Default: `"catppuccin-mocha"`
  - Values: the file names in [internal/theme/base24-schemas](../internal/theme/base24-schemas), without `.yaml`. Names are case-sensitive.

```toml
version = 1
colorscheme = 'dracula'
```

`output.colorscheme` in `config.toml` was used by older versions and is now ignored.

## Editing by hand

Edit the file while the TUI is closed: it is read once, when the TUI starts. Changing a preference in the TUI rewrites the whole file, so comments and formatting are lost.

## When something is wrong

Problems with this file never stop the TUI from starting.

| Problem | What happens |
|---|---|
| File is missing | It is created with the default values |
| Key is missing | The default value is used for that key |
| Invalid TOML, or a value of the wrong type | Defaults are used for this run and the error is logged. The file is not changed until you change a preference in the TUI, which replaces it |
| File cannot be read, e.g. permission denied | Defaults are used for this run and the error is logged |
| Unknown color scheme name | `catppuccin-mocha` is used |
| A change cannot be saved | The TUI keeps the current value and the error is logged |

Errors are only logged in debug mode (`--debug`), to `~/.config/reposcan/logs/`.

## For maintainers

The code is in [`internal/render/tui/prefs`](../internal/render/tui/prefs). `loadTuiPrefs` in `cmd/reposcan/rootCmd.go` loads the prefs, handles load errors, and passes the result to `tui.Render`.

**Prefs or config?** If the user changes it inside the TUI, it belongs in prefs. If they set it by hand or with a flag, it belongs in `config.toml`. The TUI must never write `config.toml`: that would drop the user's comments and save that run's CLI flags as permanent settings.

To add a preference:

1. Add a field with a `toml` tag to `Prefs`, and its default to `Defaults()`. Existing files without the key get the default.
2. Read it from the `prefs` field of the TUI `Model`.
3. When it changes, copy `m.prefs`, set the new value and call `prefs.SavePrefs`. Update `m.prefs` only if the save succeeds. `updateColorSchemeSwitcher` in `internal/render/tui/update.go` is an example.
4. Add it to [Keys](#keys) above.
