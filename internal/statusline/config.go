package statusline

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// LookupEnv mirrors os.LookupEnv.
type LookupEnv func(key string) (string, bool)

// OSEnv reads from the real process environment.
func OSEnv(key string) (string, bool) { return os.LookupEnv(key) }

// Platform identifies the config-path convention to use.
type Platform int

const (
	PlatformUnix Platform = iota
	PlatformMacos
	PlatformWindows
)

type moduleDefinition struct {
	ID           string
	DefaultOrder uint32
}

var moduleDefinitions = []moduleDefinition{
	{"dir", 10},
	{"branch", 20},
	{"model", 30},
	{"tokens", 40},
	{"quota", 50},
}

// ModuleConfig is the per-module user configuration.
type ModuleConfig struct {
	Enabled *bool   `json:"enabled"`
	Order   *uint32 `json:"order"`
}

// UserConfig is the on-disk configuration.
type UserConfig struct {
	Modules map[string]ModuleConfig `json:"modules"`
	Display DisplayConfig           `json:"display"`
}

// CliOverrides are command-line module hides.
type CliOverrides struct {
	HideQuota  bool
	HideModel  bool
	HideTokens bool
	HideDir    bool
	HideBranch bool
}

// EffectiveModule is a module that will be rendered.
type EffectiveModule struct {
	ID    string
	Order uint32
}

// CurrentPlatform returns the platform of the running binary.
func CurrentPlatform() Platform {
	switch runtime.GOOS {
	case "darwin":
		return PlatformMacos
	case "windows":
		return PlatformWindows
	default:
		return PlatformUnix
	}
}

func nonEmpty(get LookupEnv, key string) (string, bool) {
	v, ok := get(key)
	if !ok || v == "" {
		return "", false
	}
	return v, true
}

// DefaultConfigPathFor returns the default config path for a platform.
func DefaultConfigPathFor(platform Platform, get LookupEnv) (string, bool) {
	switch platform {
	case PlatformMacos:
		home, ok := nonEmpty(get, "HOME")
		if !ok {
			return "", false
		}
		return filepath.Join(home, "Library", "Application Support", "agy-statusline", "config.json"), true
	case PlatformWindows:
		appdata, ok := nonEmpty(get, "APPDATA")
		if !ok {
			return "", false
		}
		return filepath.Join(appdata, "agy-statusline", "config.json"), true
	default:
		base, ok := nonEmpty(get, "XDG_CONFIG_HOME")
		if !ok {
			home, hok := nonEmpty(get, "HOME")
			if !hok {
				return "", false
			}
			base = filepath.Join(home, ".config")
		}
		return filepath.Join(base, "agy-statusline", "config.json"), true
	}
}

// ResolveConfigPathWith resolves the config path using the given env.
func ResolveConfigPathWith(get LookupEnv) (string, bool) {
	if p, ok := nonEmpty(get, "AGY_STATUSLINE_CONFIG"); ok {
		return p, true
	}
	return DefaultConfigPathFor(CurrentPlatform(), get)
}

// ParseUserConfig parses raw config; whitespace-only input yields nil.
func ParseUserConfig(raw string) (*UserConfig, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	var cfg UserConfig
	if err := json.Unmarshal([]byte(raw), &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// LoadUserConfig loads config from an explicit or the default path.
func LoadUserConfig(explicit string) UserConfig {
	path := explicit
	if path == "" {
		p, ok := ResolveConfigPathWith(OSEnv)
		if !ok {
			return UserConfig{}
		}
		path = p
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if !errors.Is(err, fs.ErrNotExist) {
			fmt.Fprintf(os.Stderr, "Statusline config warning: failed to read %s: %v\n", path, err)
		}
		return UserConfig{}
	}

	cfg, err := ParseUserConfig(string(data))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Statusline config warning: failed to parse %s: %v\n", path, err)
		return UserConfig{}
	}
	if cfg == nil {
		return UserConfig{}
	}
	return *cfg
}

func cliHides(o CliOverrides, id string) bool {
	switch id {
	case "dir":
		return o.HideDir
	case "branch":
		return o.HideBranch
	case "model":
		return o.HideModel
	case "tokens":
		return o.HideTokens
	case "quota":
		return o.HideQuota
	}
	return false
}

// EffectiveModules computes the ordered list of modules to render.
func EffectiveModules(cfg UserConfig, o CliOverrides) []EffectiveModule {
	var mods []EffectiveModule
	for _, def := range moduleDefinitions {
		user, has := cfg.Modules[def.ID]
		enabled := true
		if has && user.Enabled != nil {
			enabled = *user.Enabled
		}
		if !enabled || cliHides(o, def.ID) {
			continue
		}
		order := def.DefaultOrder
		if has && user.Order != nil {
			order = *user.Order
		}
		mods = append(mods, EffectiveModule{ID: def.ID, Order: order})
	}
	sort.SliceStable(mods, func(i, j int) bool {
		if mods[i].Order != mods[j].Order {
			return mods[i].Order < mods[j].Order
		}
		return mods[i].ID < mods[j].ID
	})
	return mods
}
