package system

import (
	"errors"
	"testing"

	"nimbleterminal.dev/ntopenwith"
)

func TestSystemURLOnJS(t *testing.T) {
	src := System()
	target := ntopenwith.Target{URL: "https://example.com/"}
	for _, verb := range []ntopenwith.Verb{ntopenwith.Open, ntopenwith.Edit} {
		if apps, err := src.Apps(t.Context(), target, verb); err != nil || len(apps) != 0 {
			t.Fatalf("Apps = %v, %v", apps, err)
		}
		if _, err := src.Launch(t.Context(), target, verb, ntopenwith.App{ID: "system"}); !errors.Is(err, ntopenwith.ErrUnsupported) {
			t.Fatalf("Launch = %v", err)
		}
	}
}
