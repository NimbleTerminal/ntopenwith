package ntopenwith

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
)

func TestURLTargets(t *testing.T) {
	src := Layered(List())
	for _, target := range []Target{
		{}, {Text: true}, {Path: "file", URL: "https://example.com"}, {URL: `https://example.com/b"c`},
		{URL: "example.com"}, {URL: "https://[bad"}, {URL: "https://example.com/%ZZ"},
		{URL: `C:\dir\tool.exe`}, {URL: "c:/dir/tool.exe"}, {URL: "x:a b"}, {URL: "x:a\x00b"}, {URL: "x:a\x7fb"}, {URL: "x:a\u0085b"},
	} {
		if _, err := src.Apps(t.Context(), target, Open); err == nil {
			t.Errorf("Apps accepted %+v", target)
		}
		if _, err := src.Launch(t.Context(), target, Open, App{}); err == nil || errors.Is(err, ErrNotOffered) {
			t.Errorf("Launch(%+v) validation error = %v", target, err)
		}
	}
	for _, raw := range []string{"example.com", `C:\dir\tool.exe`, "c:/dir/tool.exe", "1a:b", "http ://bad"} {
		if got := (Target{URL: raw}).Type(); got != "" {
			t.Errorf("Target{URL: %q}.Type() = %q, want empty", raw, got)
		}
		if got := (Target{URL: raw}).Key(); got != "" {
			t.Errorf("Target{URL: %q}.Key() = %q, want empty", raw, got)
		}
	}
	for _, tc := range []struct{ url, scheme string }{
		{"HTTPS://example.com/a.txt", "https"}, {"my+app:opaque", "my+app"}, {"mailto:a@example.com", "mailto"},
	} {
		target := Target{URL: tc.url}
		normalized, err := target.Normalize()
		if err != nil || normalized.Kind != tc.scheme || target.Key() != tc.scheme || normalized.URL != tc.url {
			t.Errorf("Normalize(%q) = %+v, %v; key %q", tc.url, normalized, err, target.Key())
		}
		target.Kind = "web"
		if target.Key() != "web" || target.Type() != tc.scheme {
			t.Errorf("custom kind: Key %q Type %q", target.Key(), target.Type())
		}
	}
}

func TestURLChoicesAndLaunch(t *testing.T) {
	stubLookPath(t, "browser")
	browser := func(id string) ListApp {
		return ListApp{ID: id, Command: []string{"browser", "--open", "{}", "--end"}, Kinds: []string{"HTTPS"}, Verbs: []Verb{Open, Edit}, Terminal: true}
	}
	src := Layered(List(browser("a"), browser("b"), browser("c")), HideFor([]Verb{Open}, []string{"hTTps"}, "a"), Rank("c"))
	r := NewResolver(src, Preferences{})
	target := Target{URL: `HTTPS://example.com/?a=1&b=|^%25'x`}
	apps, err := r.Choices(t.Context(), target, Open)
	if err != nil || !slices.Equal(ids(apps), []string{"c", "b"}) {
		t.Fatalf("choices = %v, %v", apps, err)
	}
	if err := r.SetDefault(t.Context(), target, Open, "b"); err != nil {
		t.Fatal(err)
	}
	choice, err := r.Resolve(t.Context(), Target{URL: "https://other.example/"}, Open)
	if err != nil || choice.App.ID != "b" {
		t.Fatalf("resolved %+v, %v", choice, err)
	}
	cmd, err := r.Launch(t.Context(), target, Open, choice.App)
	if err != nil || cmd == nil || cmd.Process != nil || !slices.Equal(cmd.Args, []string{"browser", "--open", target.URL, "--end"}) {
		t.Fatalf("launch = %v, %v", cmd, err)
	}
	if err := r.SetHidden("b", true); err != nil {
		t.Fatal(err)
	}
	choice, err = r.Resolve(t.Context(), target, Open)
	if err != nil || !choice.Fallback || choice.App.ID != "c" {
		t.Fatalf("hidden default: %+v, %v", choice, err)
	}
	all, err := r.AllApps(t.Context(), map[string]string{"web": "https://example.com/"})
	if err != nil || !slices.Contains(ids(all), "b") {
		t.Fatalf("settings = %v, %v", all, err)
	}
}

func TestURLEdit(t *testing.T) {
	raw := fixed(App{ID: "e", Default: true})
	target := Target{URL: "custom:value", Text: true}
	for _, src := range []Source{List(TerminalEditor()), Layered(raw)} {
		apps, err := src.Apps(t.Context(), target, Edit)
		if err != nil || len(apps) != 0 {
			t.Fatalf("Apps = %v, %v", apps, err)
		}
		if _, err := src.Launch(t.Context(), target, Edit, App{ID: "e"}); !errors.Is(err, ErrUnsupported) {
			t.Errorf("Launch = %v", err)
		}
	}
	r := NewResolver(raw, Preferences{})
	if apps, err := r.Choices(t.Context(), target, Edit); err != nil || len(apps) != 0 {
		t.Fatalf("Choices = %v, %v", apps, err)
	}
	if _, err := r.Resolve(t.Context(), target, Edit); !errors.Is(err, ErrUnsupported) || strings.Contains(err.Error(), "platform") {
		t.Fatalf("Resolve = %v", err)
	}
	if _, err := r.Launch(t.Context(), target, Edit, App{ID: "e"}); !errors.Is(err, ErrUnsupported) || strings.Contains(err.Error(), "platform") || len(raw.launched) > 0 {
		t.Fatalf("Launch = %v, %v", raw.launched, err)
	}
}

func TestListOffersAURLOnlyByKind(t *testing.T) {
	stubLookPath(t, "hexview", "browser")
	src := List(
		ListApp{ID: "hexview", Verbs: []Verb{Open}, Command: []string{"hexview"}},
		ListApp{ID: "scheme", Verbs: []Verb{Open}, Kinds: []string{"https"}, Command: []string{"browser"}, Terminal: true},
		ListApp{ID: "kind", Verbs: []Verb{Open}, Kinds: []string{"web"}, Command: []string{"browser"}},
	)
	target := Target{URL: "https://example.com/", Kind: "web"}
	apps, err := src.Apps(t.Context(), target, Open)
	if err != nil || !slices.Equal(ids(apps), []string{"scheme", "kind"}) {
		t.Fatalf("Apps = %v, %v", apps, err)
	}
	if runtime.GOOS == "js" {
		return
	}
	if _, err := src.Launch(t.Context(), target, Open, App{ID: "hexview"}); !errors.Is(err, ErrNotOffered) {
		t.Fatalf("Launch of a file-only app = %v", err)
	}
	// A file still matches an app with no Kinds.
	apps, err = src.Apps(t.Context(), Target{Path: "/x/a.bin"}, Open)
	if err != nil || !slices.Equal(ids(apps), []string{"hexview"}) {
		t.Fatalf("file Apps = %v, %v", apps, err)
	}

	// On darwin a Bundle app passes -u so open dispatches the URL as a URL.
	oldOS := hostOS
	t.Cleanup(func() { hostOS = oldOS })
	hostOS = "darwin"
	bundles := t.TempDir()
	bundlePath := filepath.Join(bundles, "Safari.app")
	if err := os.Mkdir(bundlePath, 0o755); err != nil {
		t.Fatal(err)
	}
	stubBundleDirs(t, bundles)
	started := captureStart(t)
	bundleSrc := List(ListApp{ID: "safari", Verbs: []Verb{Open}, Kinds: []string{"web"}, Bundle: "Safari.app"})
	if _, err := bundleSrc.Launch(t.Context(), target, Open, App{ID: "safari"}); err != nil {
		t.Fatal(err)
	}
	if want := [][]string{{"open", "-a", bundlePath, "-u", target.URL}}; !reflect.DeepEqual(*started, want) {
		t.Fatalf("bundle URL launch = %q, want %q", *started, want)
	}
}

// A target with only a type lists and saves a default, as a settings screen
// or an --apps flag asks, but never launches.
func TestTypeOnlyTargets(t *testing.T) {
	stubLookPath(t, "pdfview", "anyview")
	src := List(
		ListApp{ID: "pdf", Verbs: []Verb{Open}, Kinds: []string{"pdf"}, Command: []string{"pdfview"}, Terminal: true},
		ListApp{ID: "any", Verbs: []Verb{Open}, Command: []string{"anyview"}, Terminal: true},
	)
	for _, target := range []Target{{Ext: ".pdf", Kind: "pdf"}, {Kind: "pdf"}, {Ext: ".PDF", Kind: "pdf", Text: true}} {
		for _, s := range []Source{src, Layered(src)} {
			apps, err := s.Apps(t.Context(), target, Open)
			if err != nil || !slices.Equal(ids(apps), []string{"pdf", "any"}) {
				t.Fatalf("Apps(%+v) = %v, %v", target, apps, err)
			}
			if cmd, err := s.Launch(t.Context(), target, Open, App{ID: "pdf"}); err == nil || cmd != nil || errors.Is(err, ErrNotOffered) {
				t.Fatalf("Launch(%+v) = %v, %v; want a path error", target, cmd, err)
			}
		}
		r := NewResolver(src, Preferences{})
		apps, err := r.Choices(t.Context(), target, Open)
		if err != nil || !slices.Equal(ids(apps), []string{"pdf", "any"}) {
			t.Fatalf("Choices(%+v) = %v, %v", target, apps, err)
		}
		if err := r.SetDefault(t.Context(), target, Open, "any"); err != nil {
			t.Fatal(err)
		}
		if choice, err := r.Resolve(t.Context(), target, Open); err != nil || choice.App.ID != "any" {
			t.Fatalf("Resolve(%+v) = %+v, %v", target, choice, err)
		}
		if cmd, err := r.Launch(t.Context(), target, Open, App{ID: "any"}); err == nil || cmd != nil || errors.Is(err, ErrNotOffered) {
			t.Fatalf("Resolver.Launch(%+v) = %v, %v; want a path error", target, cmd, err)
		}
		if _, err := target.LaunchArgument(Open); err == nil {
			t.Fatalf("LaunchArgument(%+v) gave an argument", target)
		}
	}
	// Ext alone is a type too.
	if n, err := (Target{Ext: ".txt"}).Normalize(); err != nil || n.Key() != ".txt" {
		t.Fatalf("Normalize = %+v, %v", n, err)
	}
}
