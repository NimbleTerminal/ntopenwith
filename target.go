package ntopenwith

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Verb is what to do with a target.
type Verb string

const (
	// Open opens a file, folder or URL in an app that handles its type.
	Open Verb = "open"
	// Edit changes the file; only text can be edited in a terminal editor.
	Edit Verb = "edit"
)

// Target names one file, folder or URL. A target with neither Path nor URL
// but with Ext or Kind names a type alone: it can be listed and given a
// default, as a settings screen does, but not launched.
type Target struct {
	// Path is the absolute path of the file.
	Path string
	// URL is an absolute address, passed to its handler as written. Only Open applies.
	URL string
	// Ext, when set, is the type to use instead of Path's extension, with its dot.
	Ext string
	// Kind, when set, is the program's own name for the type, such as "pdf".
	// It takes precedence over the file extension or URL scheme in preferences.
	Kind string
	// Directory is true when Path is a folder.
	Directory bool
	// Text is true when the file is text, so a terminal editor may edit it.
	Text bool
}

// Normalize checks that Path and URL are not both set, and that a target with
// neither names a type by Ext or Kind. For a URL it validates the address and
// fills an empty Kind with the lower-case scheme. A scheme of one letter is
// refused, since it is how a Windows path begins, and so is a double quote,
// which a valid URL writes as %22 and some Windows programs read as the end
// of the argument. File-only fields (Ext, Directory and Text) are cleared for
// URLs.
func (t Target) Normalize() (Target, error) {
	switch {
	case t.Path != "" && t.URL != "":
		return Target{}, errors.New("target has both Path and URL")
	case t.Path == "" && t.URL == "" && t.Ext == "" && t.Kind == "":
		return Target{}, errors.New("target needs a Path, a URL, or a type in Ext or Kind")
	}
	if t.URL == "" {
		if strings.ContainsRune(t.Path, 0) {
			return Target{}, errors.New("path contains a NUL byte")
		}
		return t, nil
	}
	if !utf8.ValidString(t.URL) || strings.IndexFunc(t.URL, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) >= 0 {
		return Target{}, errors.New("URL contains invalid text, spaces or control characters")
	}
	if strings.ContainsRune(t.URL, '"') {
		return Target{}, errors.New(`URL contains a double quote; write it as %22`)
	}
	u, err := url.Parse(t.URL)
	if err != nil {
		return Target{}, err
	}
	if u.Scheme == "" {
		return Target{}, errors.New("URL needs a scheme")
	}
	// One letter and a colon is a Windows drive, which belongs in Path.
	if len(u.Scheme) == 1 {
		return Target{}, errors.New("URL has a drive letter for a scheme; a file path belongs in Path")
	}
	if t.Kind == "" {
		t.Kind = u.Scheme
	}
	t.Ext, t.Directory, t.Text = "", false, false
	return t, nil
}

// LaunchArgument returns the checked absolute path or the original URL to
// pass to an app. A URL only supports Open. A target with only a type has
// nothing to launch and is an error.
func (t Target) LaunchArgument(v Verb) (string, error) {
	t, err := t.Normalize()
	if err != nil {
		return "", err
	}
	if t.URL != "" {
		if v != Open {
			return "", errURLOpenOnly
		}
		return t.URL, nil
	}
	return CheckPath(t.Path, t.Directory)
}

// Type is the lower-case scheme for a URL (or "" when URL has no valid
// scheme). For a file it is the lower-case extension with its dot, taken from
// Ext or Path, or "" for no extension.
func (t Target) Type() string {
	if t.URL != "" {
		scheme, _ := urlScheme(t.URL)
		return scheme
	}
	ext := t.Ext
	if ext == "" {
		ext = filepath.Ext(t.Path)
	}
	return strings.ToLower(ext)
}

// urlScheme returns the lower-case RFC 3986 scheme of s when it is at least
// two characters long (one letter and a colon is a Windows drive).
func urlScheme(s string) (string, bool) {
	scheme, _, ok := strings.Cut(s, ":")
	if !ok || len(scheme) < 2 {
		return "", false
	}
	for i := 0; i < len(scheme); i++ {
		c := scheme[i]
		switch {
		case 'a' <= c && c <= 'z', 'A' <= c && c <= 'Z':
		case i > 0 && ('0' <= c && c <= '9' || c == '+' || c == '-' || c == '.'):
		default:
			return "", false
		}
	}
	return strings.ToLower(scheme), true
}

// matchesKinds matches Kind or Type, with an empty list accepting every target.
func (t Target) matchesKinds(kinds []string) bool {
	if len(kinds) == 0 {
		return true
	}
	ext := t.Type()
	for _, kind := range kinds {
		if (t.Kind != "" && strings.EqualFold(kind, t.Kind)) ||
			(ext != "" && strings.EqualFold(kind, ext)) {
			return true
		}
	}
	return false
}

// Key is what preferences and List entries are matched on: Kind if set,
// else Type.
func (t Target) Key() string {
	if t.Kind != "" {
		return t.Kind
	}
	return t.Type()
}

// CheckPath returns path made absolute and clean, after checking that it
// exists and is a regular file, or a directory when directory is true.
// It rejects an empty path and one holding a NUL byte.
func CheckPath(path string, directory bool) (string, error) {
	if path == "" {
		return "", errors.New("empty path")
	}
	if strings.ContainsRune(path, 0) {
		return "", errors.New("path contains a NUL byte")
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	abs = filepath.Clean(abs)
	info, err := os.Stat(abs)
	if err != nil {
		return "", err
	}
	switch {
	case directory && !info.IsDir():
		return "", fmt.Errorf("%s is not a directory", abs)
	case !directory && !info.Mode().IsRegular():
		return "", fmt.Errorf("%s is not a regular file", abs)
	}
	return abs, nil
}
