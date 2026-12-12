package statusline

import (
	"os"
	"strings"
	"testing"
)

func TestFormatTokens(t *testing.T) {
	cases := map[int]string{0: "0", 999: "999", 1000: "1.0K", 2516: "2.5K", 1_500_000: "1.5M"}
	for in, want := range cases {
		if got := formatTokens(in); got != want {
			t.Errorf("%d: %s != %s", in, got, want)
		}
	}
}

func TestFormatResetTime(t *testing.T) {
	cases := map[int64]string{0: "", 59: "1m", 3600: "1h", 3660: "1h 1m", 90000: "1d 1h", 86400: "1d"}
	for in, want := range cases {
		if got := formatResetTime(in); got != want {
			t.Errorf("%d: %q != %q", in, got, want)
		}
	}
}

func TestTruncateMiddle(t *testing.T) {
	if got := truncateMiddle("short", 20); got != "short" {
		t.Error(got)
	}
	got := truncateMiddle("feature/very-long-branch-name-here", 20)
	if len([]rune(got)) != 20 || !strings.Contains(got, "...") {
		t.Errorf("%q", got)
	}
}

func TestQuotaPeriodicGemini(t *testing.T) {
	p := Payload{Quota: map[string]QuotaInfo{
		"gemini-5h":     {RemainingFraction: 0.5, ResetInSeconds: 3600},
		"gemini-weekly": {RemainingFraction: 0.9, ResetInSeconds: 90000},
		"3p-5h":         {RemainingFraction: 0.1},
	}}
	out := quotaBlock(p, "Gemini 3.1 Pro", plain)
	if !strings.Contains(out, "5h") || !strings.Contains(out, "50.0%(1h)") || !strings.Contains(out, "90.0%(1d 1h)") {
		t.Errorf("%q", out)
	}
	if strings.Contains(out, "10.0%") {
		t.Errorf("3p quota leaked: %q", out)
	}
	out = quotaBlock(p, "Claude Opus", plain)
	if !strings.Contains(out, "10.0%") || strings.Contains(out, "50.0%") {
		t.Errorf("%q", out)
	}
}

func TestQuotaMultiModelBestMatch(t *testing.T) {
	data, err := os.ReadFile("../../testdata/sample.json")
	if err != nil {
		t.Fatal(err)
	}
	out, ok, err := RenderFromInput(data, Options{
		Width:      300,
		Overrides:  CliOverrides{HideBranch: true},
		ConfigPath: "/nonexistent/config.json",
	})
	if err != nil || !ok {
		t.Fatal(err)
	}
	if !strings.Contains(out, "95.2%") {
		t.Errorf("expected gemini-3.1-pro match (95.2%%): %q", out)
	}
}

func TestQuotaNA(t *testing.T) {
	if out := quotaBlock(Payload{}, "x", plain); out != "Quota: N/A" {
		t.Errorf("%q", out)
	}
}

func TestRenderErrors(t *testing.T) {
	if _, ok, err := RenderFromInput([]byte("  \n"), Options{ConfigPath: "/nonexistent"}); ok || err != nil {
		t.Error("empty input should yield nothing")
	}
	if _, _, err := RenderFromInput([]byte("{bad"), Options{ConfigPath: "/nonexistent"}); err == nil ||
		!strings.HasPrefix(err.Error(), "Statusline Error:") {
		t.Errorf("%v", err)
	}
}

func TestQuotaNoLeadingSpaceWhenUnlabeled(t *testing.T) {
	p := Payload{Quota: map[string]QuotaInfo{
		"gemini-3.1-pro": {RemainingFraction: 0.952, ResetInSeconds: 3600},
	}}
	out := quotaBlock(p, "Gemini 3.1 Pro", plain)
	if strings.Contains(out, "Quota:  ") {
		t.Errorf("unexpected double space in quota block: %q", out)
	}
	if !strings.Contains(out, "Quota: ■■■■■ 95.2%(1h)") {
		t.Errorf("unexpected quota block: %q", out)
	}
}
