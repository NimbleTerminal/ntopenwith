package winassoc

import (
	"os"
	"os/exec"
	"slices"
	"testing"

	"golang.org/x/sys/windows"
)

// Check the native registry template parser and a real Windows child process.
// The child checks exactly what reached its argv after CreateProcess quoting.
func TestURLCommandWindows(t *testing.T) {
	const address = `https://example.com/?a=|^%25&b=\"q"\`
	if os.Getenv("NTOPENWITH_URL_CHILD") == "1" {
		if !slices.Equal(os.Args[1:], []string{"-test.run=^TestURLCommandWindows$", "--", "two words", address}) {
			t.Fatalf("child arguments = %q", os.Args[1:])
		}
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	reg := &fakeRegistry{keys: map[string][][2]string{
		`HKCR\Browser.Url\shell\open\command`: {{"", `"` + exe + `" -test.run=^TestURLCommandWindows$ -- "two words" "%L"`}},
	}}
	args, ok := URLCommand(reg, "Browser.Url", address, windows.DecomposeCommandLine)
	if !ok {
		t.Fatal("registered browser was refused")
	}
	t.Setenv("NTOPENWITH_URL_CHILD", "1")
	if output, err := exec.Command(args[0], args[1:]...).CombinedOutput(); err != nil {
		t.Fatalf("%v: %s", err, output)
	}
}
