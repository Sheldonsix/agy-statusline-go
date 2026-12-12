package statusline

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

func buildBranchBlock(cwd string, d DisplaySettings) (string, bool) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	cmd.Dir = cwd
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			msg := strings.ToLower(stderr.String())
			if strings.Contains(msg, "not a git repository") ||
				strings.Contains(msg, "not a git repo") ||
				strings.Contains(msg, "ambiguous argument 'head'") {
				return "", false
			}
			return d.WrapColor("[Git Error]", "31"), true
		}
		if errors.Is(err, exec.ErrNotFound) {
			return d.WrapColor("[Git Command Not Found]", "31"), true
		}
		return "", false
	}

	branch := strings.TrimSpace(stdout.String())
	if branch == "" {
		return "", false
	}
	branch = truncateMiddle(branch, 20)

	status := exec.Command("git", "status", "--porcelain")
	status.Dir = cwd
	out, err := status.Output()
	dirty := err == nil && strings.TrimSpace(string(out)) != ""

	text := d.ModulePrefix("branch") + branch
	if !dirty {
		return d.WrapColor("["+text+"]", "34"), true
	}
	if d.Color {
		return fmt.Sprintf("\x1b[34m[%s\x1b[31m*\x1b[34m]\x1b[0m", text), true
	}
	return "[" + text + "*]", true
}

func truncateMiddle(value string, max int) string {
	r := []rune(value)
	if len(r) <= max {
		return value
	}
	keep := (max - 3) / 2
	return string(r[:keep+1]) + "..." + string(r[len(r)-keep:])
}
