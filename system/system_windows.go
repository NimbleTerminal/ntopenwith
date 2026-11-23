//go:build windows

package system

import (
	"golang.org/x/sys/windows"

	"nimbleterminal.dev/ntopenwith"
	"nimbleterminal.dev/ntopenwith/internal/winassoc"
)

// newSource reads the registry's associations and launches through the shell.
func newSource() ntopenwith.Source {
	return &winSource{
		reg:          winassoc.OS(),
		friendly:     winassoc.FriendlyName,
		shell:        winassoc.ShellExecute,
		splitCommand: windows.DecomposeCommandLine,
		listings:     &shared,
	}
}
