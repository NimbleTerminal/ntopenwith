package winassoc

import (
	"strings"
	"testing"
)

// FuzzURLCommand checks that a registered command takes the address as one
// whole argument, in one place, and is never run through an interpreter.
func FuzzURLCommand(f *testing.F) {
	for _, seed := range []string{
		"C:\\Program Files\\Browser\\browser.exe\n--new\n%1", "browser.exe\n%L", "browser.exe\n-osint\n-url\n%u",
		"C:\\Windows\\System32\\CMD.exe\n/c\nstart\n%1", "rundll32.exe\nurl.dll,FileProtocolHandler\n%1",
		"browser.cmd\n%1", "%1.exe\n%1", "browser.exe\n--url=%1", "browser.exe\n%1\n%L", "browser.exe\n--new",
		"conhost.exe\nx.exe\n%1", "dir/wsl.exe\n%1", "x:pwsh.EXE\n%1", "browser.exe\n%1\n%2", "", "\n%1",
		"dir\\browser.exe\n%1", ".\\browser.exe\n%1", "\\dir\\browser.exe\n%1", "C:browser.exe\n%1", "\\\\server\\share\\browser.exe\n%1",
	} {
		f.Add(seed, "https://example.com/?a=1&b=|^%25\"x")
	}
	reg := &fakeRegistry{keys: map[string][][2]string{`HKCR\Browser.Url\shell\open\command`: {{"", "template"}}}}
	f.Fuzz(func(t *testing.T, command, address string) {
		args := strings.Split(command, "\n")
		split := func(string) ([]string, error) { return append([]string(nil), args...), nil }
		out, ok := URLCommand(reg, "Browser.Url", address, split)
		if !ok {
			return
		}
		if len(out) != len(args) || len(out) < 2 || out[0] != args[0] || strings.Contains(out[0], "%") {
			t.Fatalf("%q became %q", args, out)
		}
		base := strings.ToLower(out[0][strings.LastIndexAny(out[0], `:\/`)+1:])
		if !strings.HasSuffix(base, ".exe") || interpreters[base] || (strings.ContainsAny(out[0], `:\/`) && !isWinAbs(out[0])) {
			t.Fatalf("program %q accepted", out[0])
		}
		slots := 0
		for i, arg := range args[1:] {
			switch strings.ToLower(arg) {
			case "%1", "%l", "%u":
				slots++
				if out[i+1] != address {
					t.Fatalf("%q: argument %d = %q", args, i+1, out[i+1])
				}
			default:
				if out[i+1] != arg || strings.Contains(arg, "%") {
					t.Fatalf("%q became %q", args, out)
				}
			}
		}
		if slots != 1 {
			t.Fatalf("%q has %d places for the address", args, slots)
		}
	})
}
