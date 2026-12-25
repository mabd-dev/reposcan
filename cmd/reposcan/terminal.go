package reposcan

import (
	"os"

	"github.com/mattn/go-isatty"
)

// stdoutIsTerminal reports whether stdout is attached to a terminal.
// Tests replace it to simulate terminal and piped environments.
var stdoutIsTerminal = func() bool {
	fd := os.Stdout.Fd()
	return isatty.IsTerminal(fd) || isatty.IsCygwinTerminal(fd)
}
