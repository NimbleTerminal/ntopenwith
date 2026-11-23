package system

import (
	"context"
	"os/exec"
	"slices"
	"strings"

	"nimbleterminal.dev/ntopenwith"
	"nimbleterminal.dev/ntopenwith/internal/winassoc"
)

// winSource is the Source for Windows, over the registry's associations and
// the shell. It has no build tag so that its tests run on any OS with fakes;
// only the constructor that wires in the real calls is tagged.
type winSource struct {
	reg          winassoc.Registry
	splitCommand func(string) ([]string, error)
	// friendly names a ProgID's verb as Windows shows it.
	friendly func(progID, verb string) string
	// shell performs a verb on a path with the command a class registers,
	// or the type's own when class is "".
	shell func(path, verb, class string) error
	// listings keeps recent answers; Refresh clears the process's one.
	listings *cache
}

// winChoice is an app offered, with its handler (zero for the system default).
type winChoice struct {
	app     ntopenwith.App
	handler winassoc.Handler
	argv    []string
}

// offer reads what the registry offers for t and v, in the order to show:
// the default, then for Open the system default, then the other handlers.
// Names are left for Apps to fill.
func (s *winSource) offer(t ntopenwith.Target, v ntopenwith.Verb) []winChoice {
	if v != ntopenwith.Open && v != ntopenwith.Edit {
		return nil
	}
	system := winChoice{app: ntopenwith.App{ID: ntopenwith.SystemID, Name: "System default", Default: true}}
	if t.URL != "" {
		return s.urlChoices(t, system)
	}
	ext := t.Type()
	if t.Directory || ext == "" {
		// The registry associates extensions: a folder or a file without
		// one is left to the shell, and nothing edits it.
		if v == ntopenwith.Open {
			return []winChoice{system}
		}
		return nil
	}

	verb := string(v)
	def, hasDef := winassoc.Default(s.reg, ext, verb)
	var out []winChoice
	if hasDef {
		out = append(out, winChoice{app: ntopenwith.App{ID: def.ID, Default: true}, handler: def})
	}
	if v == ntopenwith.Open {
		system.app.Default = !hasDef
		out = append(out, system)
	}
	// A program is offered only when its Applications class registers the
	// verb, and is launched through that class, so Windows runs the command
	// it registered; nothing here builds a command line.
	for _, h := range winassoc.Handlers(s.reg, ext, verb) {
		if hasDef && strings.EqualFold(h.ID, def.ID) {
			continue
		}
		out = append(out, winChoice{app: ntopenwith.App{ID: h.ID}, handler: h})
	}
	return out
}

// urlChoices reads the command afresh for each scheme association. A stale
// UserChoice or a command that cannot take the URL leaves system as default.
func (s *winSource) urlChoices(t ntopenwith.Target, system winChoice) []winChoice {
	def, ids := winassoc.URLProgIDs(s.reg, t.Type())
	out := []winChoice{system}
	seen := map[string]bool{}
	for _, id := range append([]string{def}, ids...) {
		key := strings.ToLower(id)
		if id == "" || seen[key] {
			continue
		}
		seen[key] = true
		argv, ok := winassoc.URLCommand(s.reg, id, t.URL, s.splitCommand)
		if !ok {
			continue
		}
		h := winassoc.Handler{ID: "win:" + id, ProgID: id}
		c := winChoice{app: ntopenwith.App{ID: h.ID}, handler: h, argv: argv}
		if strings.EqualFold(id, def) {
			c.app.Default = true
			system.app.Default = false
			out = []winChoice{c, system}
		} else {
			out = append(out, c)
		}
	}
	return out
}

// name is what Windows calls h for verb, or the program's file name.
func (s *winSource) name(h winassoc.Handler, verb ntopenwith.Verb) string {
	if h.ProgID != "" {
		return s.friendly(h.ProgID, string(verb))
	}
	class := h.Class()
	if n := s.friendly(class, string(verb)); n != class {
		return n
	}
	return h.Exe
}

func (s *winSource) Apps(ctx context.Context, t ntopenwith.Target, v ntopenwith.Verb) ([]ntopenwith.App, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	t, err := t.Normalize()
	if err != nil || (t.URL != "" && v != ntopenwith.Open) {
		return nil, err
	}
	key := t.Type()
	if t.URL != "" {
		key = "url:" + key
	}
	if t.Directory {
		key = "folder"
	}
	return s.listings.get(key, v, func() ([]ntopenwith.App, error) {
		// Never a partial list: a caller that gave up gets the error and
		// nothing is kept.
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		var apps []ntopenwith.App
		for _, c := range s.offer(t, v) {
			if c.app.ID != ntopenwith.SystemID {
				c.app.Name = s.name(c.handler, v)
			}
			apps = append(apps, c.app)
		}
		return apps, ctx.Err()
	})
}

func (s *winSource) Launch(ctx context.Context, t ntopenwith.Target, v ntopenwith.Verb, app ntopenwith.App) (*exec.Cmd, error) {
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

	// Read the registry again rather than trust a listing that may be old:
	// the app must be offered now, for this file and verb.
	offered := s.offer(t, v)
	i := slices.IndexFunc(offered, func(c winChoice) bool { return strings.EqualFold(c.app.ID, app.ID) })
	if i < 0 {
		return nil, ntopenwith.ErrNotOffered
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if offered[i].app.ID == ntopenwith.SystemID {
		return nil, s.shell(arg, string(ntopenwith.Open), "")
	}
	if t.URL != "" {
		return nil, start(offered[i].argv)
	}
	return nil, s.shell(arg, string(v), offered[i].handler.Class())
}
