package ntopenwith

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// FuzzNormalizeURL checks what an accepted address is: unchanged, free of
// spaces and control characters, and under a scheme no Windows drive has.
func FuzzNormalizeURL(f *testing.F) {
	for _, seed := range []string{
		"https://example.com/?a=1&b=|^%25", "HTTPS://example.com/a.txt", "mailto:a@example.com",
		"my+app:opaque", "file:///a.pdf", `C:\dir\tool.exe`, "c:/dir/tool.exe", "example.com",
		"https://[bad", "https://example.com/%ZZ", `https://example.com/b"c`, "x:a b", "x:a\x00b", "x:a\u0085b", ":", "a:", "1a:b", "",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, address string) {
		if address == "" {
			t.Skip("no URL: a target with only a type")
		}
		target := Target{URL: address, Ext: ".txt", Directory: true, Text: true}
		n, err := target.Normalize()
		if err != nil {
			if _, err := target.LaunchArgument(Open); err == nil {
				t.Fatalf("%q was refused but would launch", address)
			}
			return
		}
		scheme, _, found := strings.Cut(address, ":")
		if !found || len(scheme) < 2 || n.URL != address || n.Kind != strings.ToLower(scheme) || n.Type() != n.Kind || n.Key() != n.Kind {
			t.Fatalf("Normalize(%q) = %+v", address, n)
		}
		if n.Path != "" || n.Ext != "" || n.Directory || n.Text {
			t.Fatalf("file fields kept: %+v", n)
		}
		if strings.IndexFunc(address, func(r rune) bool {
			return unicode.IsControl(r) || unicode.IsSpace(r)
		}) >= 0 || !utf8.ValidString(address) || strings.ContainsRune(address, '"') {
			t.Fatalf("accepted %q", address)
		}
		if arg, err := n.LaunchArgument(Open); err != nil || arg != address {
			t.Fatalf("LaunchArgument(Open) = %q, %v", arg, err)
		}
		if _, err := n.LaunchArgument(Edit); !errors.Is(err, ErrUnsupported) {
			t.Fatalf("LaunchArgument(Edit) = %v", err)
		}
	})
}

// FuzzSubstitute checks that a value only ever becomes a whole argument and
// never the program.
func FuzzSubstitute(f *testing.F) {
	f.Add("viewer", "/tmp/a b.png")
	f.Add("browser\n--open\n{}\n--end", "https://example.com/?a=|")
	f.Add("{}\nx", "/x")
	f.Add("app\n--file={}", "/x")
	f.Add("app\n{}\n{}", "/x")
	f.Add("", "/x")
	f.Fuzz(func(t *testing.T, command, value string) {
		argv := strings.Split(command, "\n")
		before := strings.Join(argv, "\n")
		out, err := substitute(argv, value)
		if strings.Join(argv, "\n") != before {
			t.Fatal("argv was modified")
		}
		if err != nil {
			return
		}
		holes := 0
		for i, arg := range argv {
			switch {
			case i > 0 && arg == placeholder:
				holes++
				if out[i] != value {
					t.Fatalf("%q: argument %d = %q", argv, i, out[i])
				}
			case strings.Contains(arg, placeholder) || out[i] != arg:
				t.Fatalf("%q became %q", argv, out)
			}
		}
		want := len(argv)
		if holes == 0 {
			want++
		}
		if len(out) != want || out[0] == "" || (holes == 0 && out[len(out)-1] != value) {
			t.Fatalf("%q with %q became %q", argv, value, out)
		}
	})
}

// FuzzEditorArgs splits arbitrary editor settings. It looks programs up on
// the machine, so it only asserts the shape of what is accepted.
func FuzzEditorArgs(f *testing.F) {
	for _, seed := range []string{"nano", "code --wait", `"my editor" -w`, `emacs -nw 'a b'`, `C:\Program Files\x\x.exe`, `a "b`, "", "\x00", " "} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, setting string) {
		argv, err := editorArgs(setting)
		if err != nil {
			return
		}
		if len(argv) == 0 || len(argv) > 64 || argv[0] == "" || len(setting) > 8192 || strings.ContainsRune(setting, 0) {
			t.Fatalf("editorArgs(%q) = %q", setting, argv)
		}
	})
}

// FuzzLoadPreferences checks that a file that loads holds only what the rules
// allow, and that saving and loading it again changes nothing.
func FuzzLoadPreferences(f *testing.F) {
	for _, seed := range []string{
		`{"version":1,"defaults":{"open":{"pdf":"mac:com.apple.Preview"},"edit":{".txt":"nano"}},"hidden":["xdg:a.desktop"]}`,
		`{"version":1}`, `{"version":2}`, `{"version":1,"defaults":{"run":{}}}`, `{"version":1,"extra":1}`,
		`{"version":1} {}`, `[]`, ``, `{"version":1,"defaults":{"open":{"":"a","b":"","c":"\u0007"}},"hidden":["","a","a","<&>"]}`,
		`{"defaults":{"pdf":"a"},"hidden":["b"]}`,
	} {
		f.Add([]byte(seed))
	}
	dir := f.TempDir()
	f.Fuzz(func(t *testing.T, data []byte) {
		path := filepath.Join(dir, "preferences.json")
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
		for _, load := range []func(string) (Preferences, error){LoadPreferences, LoadLegacyPreferences} {
			p, err := load(path)
			if err != nil {
				continue
			}
			for verb, entries := range p.Defaults {
				if !validVerb(verb) {
					t.Fatalf("verb %q loaded", verb)
				}
				for key, id := range entries {
					if !validPreferenceString(key) || !validPreferenceString(id) {
						t.Fatalf("default %q = %q loaded", key, id)
					}
				}
			}
			for _, id := range p.Hidden {
				if !validPreferenceString(id) {
					t.Fatalf("hidden %q loaded", id)
				}
			}
			saved := filepath.Join(dir, "saved.json")
			if err := p.Save(saved); err != nil {
				t.Fatalf("a loaded file does not save: %v", err)
			}
			again, err := LoadPreferences(saved)
			if err != nil || !reflect.DeepEqual(normalPrefs(p), normalPrefs(again)) {
				t.Fatalf("saved %+v, loaded %+v, %v", p, again, err)
			}
		}
	})
}

// normalPrefs makes empty and missing parts compare equal.
func normalPrefs(p Preferences) Preferences {
	out := Preferences{Version: preferencesVersion, Defaults: map[Verb]map[string]string{}, Hidden: append([]string{}, p.Hidden...)}
	for verb, entries := range p.Defaults {
		if len(entries) > 0 {
			out.Defaults[verb] = entries
		}
	}
	return out
}
