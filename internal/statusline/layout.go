package statusline

import "strings"

const blockSep = " | "

func joinBlocks(blocks []string) string { return strings.Join(blocks, blockSep) }

// formatStatusline lays out blocks on one line when they fit in cols columns,
// otherwise on at most two lines. Lines wider than cols are truncated.
func formatStatusline(blocks []string, cols int, layout LayoutMode, d DisplaySettings) string {
	n := len(blocks)
	if n == 0 {
		return ""
	}
	single := func() string { return truncateToWidth(joinBlocks(blocks), cols) }

	switch layout {
	case LayoutSingleLine:
		return single()
	case LayoutTwoLines:
		if n == 1 {
			return single()
		}
	default:
		if n == 1 || VisibleWidth(joinBlocks(blocks)) <= cols {
			return single()
		}
	}
	return twoLines(blocks, cols, d)
}

func twoLines(blocks []string, cols int, d DisplaySettings) string {
	m1, m2 := "+-", "+-"
	if d.Icons == IconStyleEmoji {
		m1, m2 = "╭─", "╰─"
	}
	const markerWidth = 3

	best, bestMax, bestFits := 1, 0, false
	for i := 1; i < len(blocks); i++ {
		w1 := markerWidth + VisibleWidth(joinBlocks(blocks[:i]))
		w2 := markerWidth + VisibleWidth(joinBlocks(blocks[i:]))
		mx := w1
		if w2 > mx {
			mx = w2
		}
		fits := mx <= cols
		switch {
		case i == 1:
			best, bestMax, bestFits = i, mx, fits
		case fits && !bestFits:
			best, bestMax, bestFits = i, mx, fits
		case fits == bestFits && mx < bestMax:
			best, bestMax = i, mx
		}
	}

	line1 := d.WrapColor(m1, "90") + " " + joinBlocks(blocks[:best])
	line2 := d.WrapColor(m2, "90") + " " + joinBlocks(blocks[best:])
	return truncateToWidth(line1, cols) + "\n" + truncateToWidth(line2, cols)
}
