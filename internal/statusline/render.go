package statusline

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/term"
)

// renderPayload builds the final statusline text.
func renderPayload(p Payload, modules []EffectiveModule, d DisplaySettings, widthOverride int) string {
	cwd := resolveCwd(p)
	model := modelName(p)

	var blocks []string
	for _, m := range modules {
		switch m.ID {
		case "dir":
			blocks = append(blocks, d.WrapColor(d.ModulePrefix("dir")+dirName(cwd), "36"))
		case "branch":
			if b, ok := buildBranchBlock(cwd, d); ok {
				blocks = append(blocks, b)
			}
		case "model":
			blocks = append(blocks, d.WrapColor(d.ModulePrefix("model")+model, "35"))
		case "tokens":
			blocks = append(blocks, d.WrapColor(d.ModulePrefix("tokens")+tokenDisplay(p), "33"))
		case "quota":
			blocks = append(blocks, quotaBlock(p, model, d))
		}
	}
	return formatStatusline(blocks, terminalWidth(p, widthOverride), d.Layout, d)
}

func resolveCwd(p Payload) string {
	if p.Cwd != "" {
		return p.Cwd
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return ""
}

func dirName(cwd string) string {
	base := filepath.Base(cwd)
	if base == "/" || base == "." || base == string(filepath.Separator) {
		return ""
	}
	return base
}

func modelName(p Payload) string {
	if p.Model.DisplayName != "" {
		return p.Model.DisplayName
	}
	if p.Model.ID != "" {
		return p.Model.ID
	}
	return "Unknown Model"
}

func tokenDisplay(p Payload) string {
	total := p.ContextWindow.TotalInputTokens + p.ContextWindow.TotalOutputTokens
	return fmt.Sprintf("%s (%.1f%%)", formatTokens(total), p.ContextWindow.UsedPercentage)
}

func formatTokens(n int) string {
	switch {
	case n >= 1_000_000:
		return fmt.Sprintf("%.1fM", float64(n)/1_000_000)
	case n >= 1_000:
		return fmt.Sprintf("%.1fK", float64(n)/1_000)
	}
	return strconv.Itoa(n)
}

func formatResetTime(sec int64) string {
	if sec <= 0 {
		return ""
	}
	days := sec / 86400
	hours := sec % 86400 / 3600
	mins := sec % 3600 / 60
	switch {
	case days > 0 && hours > 0:
		return fmt.Sprintf("%dd %dh", days, hours)
	case days > 0:
		return fmt.Sprintf("%dd", days)
	case hours > 0 && mins > 0:
		return fmt.Sprintf("%dh %dm", hours, mins)
	case hours > 0:
		return fmt.Sprintf("%dh", hours)
	}
	if mins < 1 {
		mins = 1
	}
	return fmt.Sprintf("%dm", mins)
}

func makeQuotaBadge(fraction float64, label string, resetSec int64, d DisplaySettings) string {
	if fraction < 0 {
		return ""
	}
	pct := fraction * 100
	color := "32"
	if pct <= 20 {
		color = "31"
	} else if pct <= 50 {
		color = "33"
	}

	const totalBars = 5
	fullBars := int(fraction * totalBars)
	var bar strings.Builder
	for i := 0; i < totalBars; i++ {
		if i < fullBars+1 {
			bar.WriteRune('■')
		} else {
			bar.WriteRune('□')
		}
	}

	reset := ""
	if resetSec > 0 {
		reset = "(" + formatResetTime(resetSec) + ")"
	}
	text := fmt.Sprintf("%s %.1f%%%s", bar.String(), pct, reset)
	if label != "" {
		text = label + " " + text
	}
	return d.WrapColor(text, color)
}

func tokenize(s string) []string {
	r := strings.NewReplacer("(", " ", ")", " ", "-", " ")
	return strings.Fields(r.Replace(strings.ToLower(s)))
}

func quotaBlock(p Payload, model string, d DisplaySettings) string {
	var badges []string

	periodic := false
	for k := range p.Quota {
		if strings.HasSuffix(k, "-5h") || strings.HasSuffix(k, "-weekly") {
			periodic = true
			break
		}
	}

	if periodic {
		key5h, key7d := "3p-5h", "3p-weekly"
		if strings.Contains(strings.ToLower(model), "gemini") {
			key5h, key7d = "gemini-5h", "gemini-weekly"
		}
		if q, ok := p.Quota[key5h]; ok {
			badges = append(badges, makeQuotaBadge(q.RemainingFraction, "5h", q.ResetInSeconds, d))
		}
		if q, ok := p.Quota[key7d]; ok {
			badges = append(badges, makeQuotaBadge(q.RemainingFraction, "7d", q.ResetInSeconds, d))
		}
	} else {
		modelTokens := tokenize(model)
		keys := make([]string, 0, len(p.Quota))
		for k := range p.Quota {
			keys = append(keys, k)
		}
		sort.Strings(keys)

		var matched *QuotaInfo
		highest := 0
		for _, k := range keys {
			keyTokens := tokenize(k)
			score := 0
			for _, t := range modelTokens {
				for _, kt := range keyTokens {
					if kt == t {
						score++
						break
					}
				}
			}
			if score > highest {
				highest = score
				q := p.Quota[k]
				matched = &q
			}
		}
		if matched != nil {
			badges = append(badges, makeQuotaBadge(matched.RemainingFraction, "", matched.ResetInSeconds, d))
		}
	}

	var values []string
	for _, b := range badges {
		if b != "" {
			values = append(values, b)
		}
	}
	prefix := d.WrapColor(d.ModulePrefix("quota"), "32")
	if len(values) == 0 {
		return prefix + "N/A"
	}
	return prefix + strings.Join(values, " ")
}

// terminalWidth resolves the width: override, payload, $COLUMNS, tty, 80.
func terminalWidth(p Payload, override int) int {
	if override > 0 {
		return override
	}
	if p.TerminalWidth > 0 {
		return p.TerminalWidth
	}
	if v, ok := os.LookupEnv("COLUMNS"); ok {
		if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 {
			return n
		}
	}
	for _, f := range []*os.File{os.Stdout, os.Stderr} {
		if w, _, err := term.GetSize(int(f.Fd())); err == nil && w > 0 {
			return w
		}
	}
	if w := ttyWidth(); w > 0 {
		return w
	}
	return 80
}
