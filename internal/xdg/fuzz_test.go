package xdg

import (
	"strings"
	"testing"
)

// FuzzExpandExec checks that whatever the Exec line says, the path or address
// lands in exactly one argument and never names the program.
func FuzzExpandExec(f *testing.F) {
	for _, seed := range []string{
		"code --new-window %F", "viewer %u", `"/opt/My App/bin/app" %U`, "app --file=%f",
		"app", "app --daemon", "app %i %c %k %%", `sh -c "echo \"%f\""`, `foo %"f"`,
		"%f", "app %f %u", "app %", `app "unterminated`, "app %d %D %n %N %v %m %f", "app %x",
		`app --file=%f""`, "app\t%U\n", `"" %f`, `app \"%f`,
	} {
		f.Add(seed, "/home/ann/My Files/a b.png")
	}
	f.Add("browser %u", "https://example.com/?a=1&b=|^%25")
	const one, two = "/tmp/\x01one", "/tmp/\x01two"
	f.Fuzz(func(t *testing.T, line, arg string) {
		if strings.Contains(line, "\x01") {
			t.Skip("the Exec line holds the marker")
		}
		e := Entry{ID: "app.desktop", Name: "Name", Icon: "icon", File: "/usr/share/applications/app.desktop", Exec: line}
		for _, isURL := range []bool{false, true} {
			expand := ExpandExec
			if isURL {
				expand = ExpandURL
			}
			a, errA := expand(e, one)
			b, errB := expand(e, two)
			if (errA == nil) != (errB == nil) {
				t.Fatalf("%q: the argument decided the outcome: %v, %v", line, errA, errB)
			}
			// Any argument takes the same road as the markers did.
			if got, err := expand(e, arg); arg != "" && (err == nil) != (errA == nil) {
				t.Fatalf("%q with %q: %q, %v; with a marker: %v", line, arg, got, err, errA)
			} else if err == nil && len(got) != len(a) {
				t.Fatalf("%q with %q: %d arguments, with a marker %d", line, arg, len(got), len(a))
			}
			if errA != nil {
				continue
			}
			if len(a) != len(b) || len(a) < 2 || a[0] == "" || a[0] != b[0] {
				t.Fatalf("%q: %q and %q", line, a, b)
			}
			held := -1
			for i := range a {
				if a[i] == b[i] {
					continue
				}
				if held != -1 {
					t.Fatalf("%q: the argument is in two places: %q", line, a)
				}
				held = i
			}
			if held < 1 || strings.Count(strings.Join(a, "\x00"), one) != 1 || strings.Replace(a[held], one, two, 1) != b[held] {
				t.Fatalf("%q: argument %d of %q and %q", line, held, a, b)
			}
			if isURL && a[held] != one {
				t.Fatalf("%q: the address is inside %q", line, a[held])
			}
		}
	})
}

// FuzzKeyFiles reads arbitrary bytes as a desktop entry and as a
// mimeapps.list, and expands whatever Exec line comes out.
func FuzzKeyFiles(f *testing.F) {
	for _, seed := range []string{
		"[Desktop Entry]\nType=Application\nName=App\nExec=app %f\nMimeType=image/png;text/plain;\n",
		"\xef\xbb\xbf[Desktop Entry]\nType=Link\n",
		"[Desktop Entry]\nExec=a\\sb \\\\ \\x %U\nCategories=A\\;B;;C\nTerminal=true\n",
		"# comment\nName=before a group\n[Other]\nExec=no\n[Desktop Entry]\nName[de]=x\n=\n[\n]\n",
		"[Default Applications]\nimage/png=a.desktop;b.desktop;\n[Added Associations]\nx-scheme-handler/https=c.desktop\n[Removed Associations]\ntext/plain=;\n",
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, data []byte) {
		if e, ok := parseDesktop(data); ok {
			for _, expand := range []func(Entry, string) ([]string, error){ExpandExec, ExpandURL} {
				if argv, err := expand(e, "/tmp/a.png"); err == nil && (len(argv) < 2 || argv[0] == "") {
					t.Fatalf("Exec %q gave %q", e.Exec, argv)
				}
			}
			for _, list := range [][]string{e.MimeTypes, e.Categories, e.OnlyShowIn, e.NotShowIn} {
				for _, item := range list {
					if item == "" {
						t.Fatalf("an empty list item in %q", list)
					}
				}
			}
		}
		m := (&Index{}).parseMimeapps(data)
		for _, group := range []map[string][]string{m.defaults, m.added, m.removed} {
			for mime, ids := range group {
				for _, id := range ids {
					if id == "" {
						t.Fatalf("an empty ID for %q", mime)
					}
				}
			}
		}
	})
}
