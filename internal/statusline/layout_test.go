package statusline

import (
	"strings"
	"testing"
)

var plain = DisplaySettings{Color: false, Icons: IconStyleASCII, Layout: LayoutAuto}

var sampleBlocks = []string{
	"Dir: agy-statusline-go",
	"[Git: main*]",
	"Model: Gemini 3.1 Pro (High)",
	"Tokens: 2.5K (0.1%)",
	"Quota:  ■■■■■ 95.2%(6d 23h)",
}

func TestLayoutFitsOneLine(t *testing.T) {
	out := formatStatusline(sampleBlocks, 200, LayoutAuto, plain)
	if strings.Contains(out, "\n") {
		t.Errorf("expected single line: %q", out)
	}
}

func TestLayoutAutoOverflowTwoLines(t *testing.T) {
	for _, cols := range []int{80, 100} {
		out := formatStatusline(sampleBlocks, cols, LayoutAuto, plain)
		lines := strings.Split(out, "\n")
		if len(lines) != 2 {
			t.Fatalf("cols=%d: want 2 lines, got %q", cols, out)
		}
		for _, l := range lines {
			if VisibleWidth(l) > cols {
				t.Errorf("cols=%d line too wide: %q", cols, l)
			}
		}
		idx := -1
		for _, b := range sampleBlocks {
			i := strings.Index(out, b)
			if i < 0 || i <= idx {
				t.Errorf("block %q missing or out of order in %q", b, out)
			}
			idx = i
		}
	}
}

func TestLayoutTinyWidthStillTwoLines(t *testing.T) {
	out := formatStatusline(sampleBlocks, 20, LayoutAuto, plain)
	lines := strings.Split(out, "\n")
	if len(lines) > 2 {
		t.Fatalf("more than two lines: %q", out)
	}
	for _, l := range lines {
		if VisibleWidth(l) > 20 {
			t.Errorf("too wide: %q", l)
		}
	}
}

func TestLayoutSingleLineNeverBreaks(t *testing.T) {
	out := formatStatusline(sampleBlocks, 40, LayoutSingleLine, plain)
	if strings.Contains(out, "\n") || VisibleWidth(out) > 40 {
		t.Errorf("bad single line: %q", out)
	}
}

func TestLayoutTwoLinesForced(t *testing.T) {
	out := formatStatusline(sampleBlocks, 300, LayoutTwoLines, plain)
	if len(strings.Split(out, "\n")) != 2 {
		t.Errorf("expected two lines: %q", out)
	}
}

func TestLayoutOneBlockOverflow(t *testing.T) {
	out := formatStatusline([]string{"Dir: a-very-long-directory-name"}, 10, LayoutAuto, plain)
	if strings.Contains(out, "\n") || VisibleWidth(out) > 10 || !strings.Contains(out, "…") {
		t.Errorf("bad: %q", out)
	}
}

func TestLayoutEmoji(t *testing.T) {
	d := DisplaySettings{Icons: IconStyleEmoji}
	out := formatStatusline(sampleBlocks, 60, LayoutAuto, d)
	if !strings.HasPrefix(out, "╭─ ") || !strings.Contains(out, "\n╰─ ") {
		t.Errorf("bad markers: %q", out)
	}
}
