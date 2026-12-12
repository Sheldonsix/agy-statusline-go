package statusline

import (
	"strings"
	"testing"
)

func TestVisibleWidth(t *testing.T) {
	cases := map[string]int{
		"\x1b[36m📁 abc\x1b[0m": 6,
		"⚡ ":                   3,
		"■□":                   2,
		"中文":                   4,
		"╭─ x":                 4,
	}
	for s, want := range cases {
		if got := VisibleWidth(s); got != want {
			t.Errorf("%q: got %d want %d", s, got, want)
		}
	}
}

func TestTruncateToWidth(t *testing.T) {
	s := "\x1b[36m📁 hello world\x1b[0m"
	got := truncateToWidth(s, 8)
	if !strings.HasSuffix(got, "…\x1b[0m") {
		t.Errorf("bad suffix: %q", got)
	}
	if w := VisibleWidth(got); w > 8 {
		t.Errorf("width %d > 8", w)
	}
	if got := truncateToWidth("abc", 5); got != "abc" {
		t.Errorf("unexpected %q", got)
	}
	if got := truncateToWidth("abcdef", 4); got != "abc…" {
		t.Errorf("unexpected %q", got)
	}
	if got := truncateToWidth("abc", 0); got != "" {
		t.Errorf("unexpected %q", got)
	}
}
