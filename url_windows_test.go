package ntopenwith

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"

	"golang.org/x/sys/windows"
)

// A program such as a browser registered with "--single-argument %1" reads
// the rest of its command line as written, not the parsed argv. So an address
// that Normalize accepts must reach the command line byte for byte, with no
// quotes or backslashes added by process quoting. The child checks the raw
// command line that CreateProcess gave it.
func TestURLReachesTheWindowsCommandLineUnquoted(t *testing.T) {
	addresses := []string{
		`https://example.com/?a=|^%25&b=1`,
		`https://example.com/a\b\`,
		`https://example.com/?q='&x=%22&y=<>(){};,!$*`,
		`my+app:opaque\\value\`,
	}
	if i := os.Getenv("NTOPENWITH_URL_LINE"); i != "" {
		want := addresses[int(i[0]-'0')]
		line := windows.UTF16PtrToString(syscall.GetCommandLine())
		if !strings.HasSuffix(line, " --single-argument "+want) {
			t.Fatalf("command line %q does not end in the address %q", line, want)
		}
		return
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	for i, address := range addresses {
		n, err := (Target{URL: address}).Normalize()
		if err != nil {
			t.Fatalf("Normalize(%q) = %v", address, err)
		}
		if got := syscall.EscapeArg(n.URL); got != address {
			t.Errorf("process quoting turns %q into %q", address, got)
		}
		// "--" ends the test binary's own flags, so it does not reject the rest.
		cmd := exec.Command(exe, "-test.run=^TestURLReachesTheWindowsCommandLineUnquoted$", "--", "--single-argument", n.URL)
		cmd.Env = append(os.Environ(), "NTOPENWITH_URL_LINE="+string(rune('0'+i)))
		if output, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%q: %v: %s", address, err, output)
		}
	}
	// What process quoting would change is what Normalize refuses.
	for _, address := range []string{`https://example.com/b"c`, "https://example.com/b c", "https://example.com/b\tc"} {
		if _, err := (Target{URL: address}).Normalize(); err == nil {
			t.Errorf("Normalize accepted %q, which process quoting rewrites to %q", address, syscall.EscapeArg(address))
		}
	}
}
