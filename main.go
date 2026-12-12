package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/Sheldonsix/agy-statusline-go/internal/statusline"
)

var version = "0.1.0"

func main() {
	var (
		config     = flag.String("config", "", "config file path (default: $AGY_STATUSLINE_CONFIG or platform default)")
		hideQuota  = flag.Bool("hide-quota", false, "hide quota")
		hideModel  = flag.Bool("hide-model", false, "hide model")
		hideTokens = flag.Bool("hide-tokens", false, "hide tokens")
		hideDir    = flag.Bool("hide-dir", false, "hide directory name")
		hideBranch = flag.Bool("hide-branch", false, "hide git branch")
		layout     = flag.String("layout", "", "layout: auto, single_line, two_lines (overrides config)")
		width      = flag.Int("width", 0, "terminal width override")
		showVer    = flag.Bool("version", false, "print version")
	)
	flag.Parse()

	if *showVer {
		fmt.Println("agy-statusline-go", version)
		return
	}

	opts := statusline.Options{
		ConfigPath: *config,
		Width:      *width,
		Overrides: statusline.CliOverrides{
			HideQuota:  *hideQuota,
			HideModel:  *hideModel,
			HideTokens: *hideTokens,
			HideDir:    *hideDir,
			HideBranch: *hideBranch,
		},
	}
	if *layout != "" {
		var m statusline.LayoutMode
		if err := m.UnmarshalText([]byte(*layout)); err != nil {
			fmt.Fprintln(os.Stderr, "invalid --layout:", err)
			os.Exit(2)
		}
		opts.Layout = &m
	}

	input, _ := io.ReadAll(os.Stdin)
	out, ok, err := statusline.RenderFromInput(input, opts)
	if err != nil {
		fmt.Printf("\x1b[31m%s\x1b[0m\n", err)
		os.Exit(1)
	}
	if ok {
		fmt.Println(out)
	}
}
