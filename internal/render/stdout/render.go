package stdout

import (
	"fmt"
	"io"
	"os"
)

// Warnings prints a list of warning messages with a highlighted prefix.
func Warnings(warnings []string) {
	_ = writeWarnings(os.Stdout, warnings)
}

func writeWarnings(w io.Writer, warnings []string) error {
	for _, warn := range warnings {
		if _, err := fmt.Fprintf(w, "%s %s\n", YellowS("Warning:"), escapeControlChars(warn)); err != nil {
			return err
		}
	}
	return nil
}

// Warning prints a single warning message with a highlighted prefix.
func Warning(warning string) {
	fmt.Printf("%s %s\n", YellowS("Warning:"), warning)
}

// Error prints a single error message with a highlighted prefix.
func Error(msg string) {
	fmt.Printf("%s %s\n", RedB("Error:"), msg)
}
