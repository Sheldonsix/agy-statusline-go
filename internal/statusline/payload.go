package statusline

// Model describes the active model.
type Model struct {
	ID          string `json:"id"`
	DisplayName string `json:"display_name"`
}

// ContextWindow holds token usage information.
type ContextWindow struct {
	TotalInputTokens  int     `json:"total_input_tokens"`
	TotalOutputTokens int     `json:"total_output_tokens"`
	UsedPercentage    float64 `json:"used_percentage"`
}

// QuotaInfo holds a single quota entry.
type QuotaInfo struct {
	RemainingFraction float64 `json:"remaining_fraction"`
	ResetInSeconds    int64   `json:"reset_in_seconds"`
}

// Payload is the JSON document Antigravity sends on stdin.
type Payload struct {
	Cwd           string               `json:"cwd"`
	TerminalWidth int                  `json:"terminal_width"`
	Model         Model                `json:"model"`
	ContextWindow ContextWindow        `json:"context_window"`
	Quota         map[string]QuotaInfo `json:"quota"`
}
