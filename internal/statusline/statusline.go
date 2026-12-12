package statusline

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Options are the runtime options coming from the command line.
type Options struct {
	ConfigPath string
	Overrides  CliOverrides
	Layout     *LayoutMode // CLI layout override
	Width      int         // CLI width override; 0 = unset
}

// RenderFromInput renders the statusline. The bool is false when there is
// nothing to print (empty input).
func RenderFromInput(input []byte, opts Options) (string, bool, error) {
	cfg := LoadUserConfig(opts.ConfigPath)
	display := NewDisplaySettings(cfg.Display, OSEnv)
	if opts.Layout != nil {
		display.Layout = *opts.Layout
	}
	modules := EffectiveModules(cfg, opts.Overrides)

	if strings.TrimSpace(string(input)) == "" {
		return "", false, nil
	}

	var p Payload
	if err := json.Unmarshal(input, &p); err != nil {
		return "", false, fmt.Errorf("Statusline Error: %v", err)
	}
	return renderPayload(p, modules, display, opts.Width), true, nil
}
