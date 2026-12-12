package statusline

import (
	"fmt"
	"strings"
)

// ColorMode controls ANSI colors.
type ColorMode string

// IconMode controls icon style.
type IconMode string

// LayoutMode controls line layout.
type LayoutMode string

const (
	ColorAuto   ColorMode = "auto"
	ColorAlways ColorMode = "always"
	ColorNever  ColorMode = "never"

	IconAuto  IconMode = "auto"
	IconEmoji IconMode = "emoji"
	IconASCII IconMode = "ascii"
	IconNone  IconMode = "none"

	LayoutAuto       LayoutMode = "auto"
	LayoutSingleLine LayoutMode = "single_line"
	LayoutTwoLines   LayoutMode = "two_lines"
)

// UnmarshalText validates the color mode.
func (m *ColorMode) UnmarshalText(b []byte) error {
	switch v := ColorMode(b); v {
	case ColorAuto, ColorAlways, ColorNever:
		*m = v
		return nil
	}
	return fmt.Errorf("unknown color mode %q", string(b))
}

// UnmarshalText validates the icon mode.
func (m *IconMode) UnmarshalText(b []byte) error {
	switch v := IconMode(b); v {
	case IconAuto, IconEmoji, IconASCII, IconNone:
		*m = v
		return nil
	}
	return fmt.Errorf("unknown icon mode %q", string(b))
}

// UnmarshalText validates the layout mode.
func (m *LayoutMode) UnmarshalText(b []byte) error {
	switch v := LayoutMode(b); v {
	case LayoutAuto, LayoutSingleLine, LayoutTwoLines:
		*m = v
		return nil
	}
	return fmt.Errorf("unknown layout mode %q", string(b))
}

// DisplayConfig is the user-facing display configuration.
type DisplayConfig struct {
	Color  *ColorMode  `json:"color"`
	Icons  *IconMode   `json:"icons"`
	Layout *LayoutMode `json:"layout"`
}

// IconStyle is the resolved icon style.
type IconStyle int

const (
	IconStyleEmoji IconStyle = iota
	IconStyleASCII
	IconStyleNone
)

// DisplaySettings are the resolved display settings.
type DisplaySettings struct {
	Color  bool
	Icons  IconStyle
	Layout LayoutMode
}

// NewDisplaySettings resolves settings from config and environment.
func NewDisplaySettings(cfg DisplayConfig, get LookupEnv) DisplaySettings {
	term, _ := get("TERM")
	dumb := strings.EqualFold(term, "dumb")
	_, noColor := get("NO_COLOR")

	colorMode := ColorAuto
	if cfg.Color != nil {
		colorMode = *cfg.Color
	}
	var color bool
	switch colorMode {
	case ColorAlways:
		color = true
	case ColorNever:
		color = false
	default:
		color = !noColor && !dumb
	}

	iconMode := IconAuto
	if cfg.Icons != nil {
		iconMode = *cfg.Icons
	}
	var icons IconStyle
	switch iconMode {
	case IconEmoji:
		icons = IconStyleEmoji
	case IconASCII:
		icons = IconStyleASCII
	case IconNone:
		icons = IconStyleNone
	default:
		if dumb {
			icons = IconStyleASCII
		} else {
			icons = IconStyleEmoji
		}
	}

	layout := LayoutAuto
	if cfg.Layout != nil {
		layout = *cfg.Layout
	}
	return DisplaySettings{Color: color, Icons: icons, Layout: layout}
}

// Icon returns the icon for a module.
func (d DisplaySettings) Icon(id string) string {
	if d.Icons != IconStyleEmoji {
		return ""
	}
	switch id {
	case "dir":
		return "📁 "
	case "branch":
		return "🌿 "
	case "model":
		return "🤖 "
	case "tokens":
		return "🧠 "
	case "quota":
		return "⚡ "
	}
	return ""
}

// ModulePrefix returns the icon plus label for a module.
func (d DisplaySettings) ModulePrefix(id string) string {
	label := ""
	if d.Icons == IconStyleEmoji {
		switch id {
		case "tokens":
			label = "Tokens: "
		case "quota":
			label = "Quota: "
		}
	} else {
		switch id {
		case "dir":
			label = "Dir: "
		case "branch":
			label = "Git: "
		case "model":
			label = "Model: "
		case "tokens":
			label = "Tokens: "
		case "quota":
			label = "Quota: "
		}
	}
	return d.Icon(id) + label
}

// WrapColor wraps text in an ANSI color if color is enabled.
func (d DisplaySettings) WrapColor(text, code string) string {
	if d.Color {
		return "\x1b[" + code + "m" + text + "\x1b[0m"
	}
	return text
}
