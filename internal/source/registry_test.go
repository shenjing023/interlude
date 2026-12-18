package source

import (
	"context"
	"testing"
)

type stubSource struct {
	key, label string
}

func (s stubSource) Key() string   { return s.key }
func (s stubSource) Label() string { return s.label }
func (s stubSource) Search(context.Context, string, int) ([]Track, error) {
	return nil, nil
}
func (s stubSource) Resolve(context.Context, string) (Stream, error) {
	return Stream{}, nil
}

func TestRegistryRoutingAndIDs(t *testing.T) {
	reg := NewRegistry(
		stubSource{key: "netease", label: "网易云"},
		stubSource{key: "bilibili", label: "B站"},
		stubSource{key: "youtube", label: "YouTube"},
	)

	if got := reg.NormalizeFilter("BILIBILI"); got != "bilibili" {
		t.Fatalf("NormalizeFilter = %q, want bilibili", got)
	}
	if got := reg.NormalizeFilter("unknown"); got != "all" {
		t.Fatalf("NormalizeFilter unknown = %q, want all", got)
	}
	if targets := reg.Targets("all"); len(targets) != 3 {
		t.Fatalf("Targets(all) len = %d, want 3", len(targets))
	}
	if targets := reg.Targets("youtube"); len(targets) != 1 || targets[0].Key() != "youtube" {
		t.Fatalf("Targets(youtube) = %+v", targets)
	}
	if got := reg.Label("bilibili"); got != "B站" {
		t.Fatalf("Label(bilibili) = %q, want B站", got)
	}

	id := FormatID("netease", "12345")
	if id != "r:netease:12345" {
		t.Fatalf("FormatID = %q", id)
	}
	src, raw, ok := ParseID(id)
	if !ok || src != "netease" || raw != "12345" {
		t.Fatalf("ParseID = (%q, %q, %v)", src, raw, ok)
	}
	if _, _, ok := ParseID("bad-id"); ok {
		t.Fatal("expected ParseID to fail on invalid ID")
	}
}
