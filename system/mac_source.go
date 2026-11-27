package system

import (
	"context"
	"os/exec"
	"slices"

	"nimbleterminal.dev/ntopenwith"
	"nimbleterminal.dev/ntopenwith/internal/launchservices"
)

// macSource is the Source for macOS, over Launch Services. It has no build
// tag so that its tests run on any OS with a fake; only the constructor that
// loads the frameworks is tagged.
type macSource struct {
	ls launchservices.Services
	// listings keeps recent answers; Refresh clears the process's one.
	listings *cache
}

func newMacSource(ls launchservices.Services, listings *cache) *macSource {
	return &macSource{ls: ls, listings: listings}
}

// macChoice is an app offered, with its bundle (zero for the system default).
type macChoice struct {
	app    ntopenwith.App
	bundle launchservices.Bundle
}

// macKey is the cache key for t. A file is asked about by its path, and
// Launch Services honors a per-file "Open with" choice, so a file's listing
// is its own; a target with Ext is asked about by that type and shared by it.
// An address is shared by its scheme, except a file address, whose answer is
// the file's.
func macKey(t ntopenwith.Target) string {
	if t.URL != "" {
		if scheme := t.Type(); scheme != "file" {
			return "url:" + scheme
		}
		return "url:" + t.URL
	}
	if t.Ext == "" {
		return "path:" + t.Path
	}
	return t.Type()
}

// offer asks Launch Services what it offers for t and v, in the order to
// show: its default, then for Open the system default, then the others.
func (s *macSource) offer(t ntopenwith.Target, v ntopenwith.Verb) ([]macChoice, error) {
	system := macChoice{app: ntopenwith.App{ID: ntopenwith.SystemID, Name: "System default", Default: true}}
	var role launchservices.Role
	switch v {
	case ntopenwith.Open:
		role = launchservices.Viewer | launchservices.Editor
	case ntopenwith.Edit:
		role = launchservices.Editor
	default:
		return nil, nil
	}
	if t.Directory && t.URL == "" {
		// A folder opens in the Finder; nothing edits one.
		if v == ntopenwith.Open {
			return []macChoice{system}, nil
		}
		return nil, nil
	}

	value, defaultFor, list := t.Path, s.ls.DefaultForFile, s.ls.ForFile
	switch {
	case t.URL != "":
		role = launchservices.All
		value, defaultFor, list = t.URL, s.ls.DefaultForURL, s.ls.ForURL
	case t.Ext != "":
		value, defaultFor, list = t.Type(), s.ls.DefaultForType, s.ls.ForType
	}
	def, hasDef, err := defaultFor(value, role)
	if err != nil {
		return nil, err
	}
	bundles, err := list(value, role)
	if err != nil {
		return nil, err
	}
	hasDef = hasDef && def.ID != "" && def.Path != ""

	var out []macChoice
	seen := map[string]bool{}
	add := func(b launchservices.Bundle, isDefault bool) {
		// A bundle without an ID cannot be named in preferences, nor one
		// without a path launched.
		if b.ID == "" || b.Path == "" || seen[b.ID] {
			return
		}
		seen[b.ID] = true
		out = append(out, macChoice{
			app:    ntopenwith.App{ID: "mac:" + b.ID, Name: b.Name, Default: isDefault},
			bundle: b,
		})
	}
	if hasDef {
		add(def, true)
	}
	if v == ntopenwith.Open {
		system.app.Default = !hasDef
		out = append(out, system)
	}
	for _, b := range bundles {
		add(b, false)
	}
	return out, nil
}

func (s *macSource) Apps(ctx context.Context, t ntopenwith.Target, v ntopenwith.Verb) ([]ntopenwith.App, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	t, err := t.Normalize()
	if err != nil || (t.URL != "" && v != ntopenwith.Open) {
		return nil, err
	}
	key := macKey(t)
	if t.Directory {
		key = "folder"
	}
	return s.listings.get(key, v, func() ([]ntopenwith.App, error) {
		// Never a partial list: a caller that gave up gets the error and
		// nothing is kept.
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		offered, err := s.offer(t, v)
		if err != nil {
			return nil, err
		}
		var apps []ntopenwith.App
		for _, c := range offered {
			apps = append(apps, c.app)
		}
		return apps, ctx.Err()
	})
}

func (s *macSource) Launch(ctx context.Context, t ntopenwith.Target, v ntopenwith.Verb, app ntopenwith.App) (*exec.Cmd, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	arg, err := t.LaunchArgument(v)
	if err != nil {
		return nil, err
	}
	if t.Path != "" {
		t.Path = arg
	}

	// Ask again rather than trust a listing that may be old: the app must be
	// offered now, for this file and verb.
	offered, err := s.offer(t, v)
	if err != nil {
		return nil, err
	}
	i := slices.IndexFunc(offered, func(c macChoice) bool { return c.app.ID == app.ID })
	if i < 0 {
		return nil, ntopenwith.ErrNotOffered
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if t.URL != "" {
		// -u forces URL dispatch even when a relative path in the working
		// directory matches the address.
		if app.ID == ntopenwith.SystemID {
			return nil, start([]string{"open", "-u", arg})
		}
		// The bundle is named by its path, as for a file, so that of two
		// copies of an app the one listed is the one started.
		return nil, start([]string{"open", "-a", offered[i].bundle.Path, "-u", arg})
	}
	if app.ID == ntopenwith.SystemID {
		return nil, start([]string{"open", arg})
	}
	return nil, start([]string{"open", "-a", offered[i].bundle.Path, arg})
}
