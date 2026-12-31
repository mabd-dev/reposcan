package tui

import (
	"github.com/mabd-dev/reposcan/internal/render/tui/common"
)

var reposTableKeybindings = []common.Keybinding{
	{
		Key:         "↑/↓",
		Description: "Navigate up and down (or j/k)",
		ShortDesc:   "Navigate",
	},
	{
		Key:         "←/→",
		Description: "Switch panel between unstaged changes and stashes (or h/l)",
		ShortDesc:   "Switch panel",
	},
	{
		Key:         "c",
		Description: "Copy repo path to clipboard",
		ShortDesc:   "Copy Path",
	},
	{
		Key:         "r",
		Description: "Refresh list",
		ShortDesc:   "Refresh list",
	},
	{
		Key:         "/",
		Description: "Filter by repo, branch or path",
		ShortDesc:   "Filter",
	},
	{
		Key:         "ctrl+t",
		Description: "Open theme switcher",
		ShortDesc:   "Change Theme",
	},
	{
		Key:         "q",
		Description: "Quit",
		ShortDesc:   "Quit",
	},
}

// Not needed anymore. Repos table filter textfield is placed on top of footer
var reposTableFilterKeybindings = []common.Keybinding{
	{
		Key:         "<enter>",
		Description: "Apply and move cursor to repos table",
		ShortDesc:   "Apply",
	},
	{
		Key:         "<esc>",
		Description: "Hide and cancel filter",
		ShortDesc:   "Cancel",
	},
}

var helpPopupKeybindings = []common.Keybinding{
	{
		Key:         "q/<esc>",
		Description: "Close Popup",
		ShortDesc:   "Close",
	},
}

var themeSwitcherKeybindings = []common.Keybinding{
	{
		Key:         "↑/↓",
		Description: "Navigate up and down (or j/k)",
		ShortDesc:   "Navigate",
	},
	{
		Key:         "/",
		Description: "Filter by name",
		ShortDesc:   "Filter",
	},
	{
		Key:         "<enter>",
		Description: "Apply theme",
		ShortDesc:   "Apply",
	},
	{
		Key:         "q/<esc>",
		Description: "Close popup",
		ShortDesc:   "Close",
	},
}

// Shown while typing in the theme switcher's filter
var themeSwitcherFilterKeybindings = []common.Keybinding{
	{
		Key:         "<enter>",
		Description: "Apply filter and move cursor to themes list",
		ShortDesc:   "Apply",
	},
	{
		Key:         "<esc>",
		Description: "Clear filter and move cursor to themes list",
		ShortDesc:   "Cancel",
	},
}
