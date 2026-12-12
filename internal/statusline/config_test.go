package statusline

import (
	"path/filepath"
	"strings"
	"testing"
)

func fakeEnv(vars map[string]string) LookupEnv {
	return func(k string) (string, bool) {
		v, ok := vars[k]
		return v, ok
	}
}

func TestDefaultConfigPathPlatforms(t *testing.T) {
	p, _ := DefaultConfigPathFor(PlatformUnix, fakeEnv(map[string]string{"XDG_CONFIG_HOME": "/home/me/.config-custom"}))
	if want := filepath.Join("/home/me/.config-custom", "agy-statusline", "config.json"); p != want {
		t.Errorf("unix: %s != %s", p, want)
	}
	p, _ = DefaultConfigPathFor(PlatformMacos, fakeEnv(map[string]string{"HOME": "/Users/me"}))
	if want := filepath.Join("/Users/me", "Library", "Application Support", "agy-statusline", "config.json"); p != want {
		t.Errorf("macos: %s != %s", p, want)
	}
	p, _ = DefaultConfigPathFor(PlatformWindows, fakeEnv(map[string]string{"APPDATA": `C:\Users\me\AppData\Roaming`}))
	if want := filepath.Join(`C:\Users\me\AppData\Roaming`, "agy-statusline", "config.json"); p != want {
		t.Errorf("windows: %s != %s", p, want)
	}
	if _, ok := DefaultConfigPathFor(PlatformUnix, fakeEnv(map[string]string{"HOME": ""})); ok {
		t.Error("empty HOME should be unset")
	}
}

func TestConfigPathEnvOverrideWins(t *testing.T) {
	p, ok := ResolveConfigPathWith(fakeEnv(map[string]string{"AGY_STATUSLINE_CONFIG": "/tmp/custom.json"}))
	if !ok || p != "/tmp/custom.json" {
		t.Errorf("got %q %v", p, ok)
	}
}

func TestEffectiveModules(t *testing.T) {
	f, tr := false, true
	five, fifty := uint32(5), uint32(50)
	cfg := UserConfig{Modules: map[string]ModuleConfig{
		"model":  {Enabled: &f},
		"tokens": {Enabled: &tr, Order: &five},
		"dir":    {Enabled: &tr, Order: &fifty},
	}}
	mods := EffectiveModules(cfg, CliOverrides{HideQuota: true})
	pos := map[string]int{}
	for i, m := range mods {
		pos[m.ID] = i
	}
	if _, ok := pos["model"]; ok {
		t.Error("model should be disabled")
	}
	if _, ok := pos["quota"]; ok {
		t.Error("quota should be hidden")
	}
	if pos["tokens"] >= pos["dir"] {
		t.Error("tokens should precede dir")
	}
}

func TestDisplayDumbTerm(t *testing.T) {
	a, e, l := ColorAuto, IconAuto, LayoutAuto
	s := NewDisplaySettings(DisplayConfig{Color: &a, Icons: &e, Layout: &l},
		fakeEnv(map[string]string{"TERM": "dumb", "NO_COLOR": "1"}))
	if s.Color || s.Icons != IconStyleASCII || s.Layout != LayoutAuto {
		t.Errorf("%+v", s)
	}
}

func TestDisplayForcedPlain(t *testing.T) {
	a, e, l := ColorNever, IconNone, LayoutSingleLine
	s := NewDisplaySettings(DisplayConfig{Color: &a, Icons: &e, Layout: &l}, fakeEnv(nil))
	if s.Color || s.Icons != IconStyleNone || s.Layout != LayoutSingleLine {
		t.Errorf("%+v", s)
	}
	if s.Icon("dir") != "" || s.WrapColor("text", "31") != "text" {
		t.Error("expected plain output")
	}
}

func TestEmptyConfigIgnored(t *testing.T) {
	cfg, err := ParseUserConfig("  \n")
	if err != nil || cfg != nil {
		t.Errorf("%v %v", cfg, err)
	}
}

func TestUnknownEnumRejected(t *testing.T) {
	for _, raw := range []string{
		`{"display":{"layout":"three_lines"}}`,
		`{"display":{"color":"purple"}}`,
		`{"display":{"icons":"x"}}`,
	} {
		if _, err := ParseUserConfig(raw); err == nil {
			t.Errorf("expected error for %s", raw)
		}
	}
	cfg, err := ParseUserConfig(`{"display":{"layout":"two_lines"}}`)
	if err != nil || *cfg.Display.Layout != LayoutTwoLines {
		t.Errorf("%v %v", cfg, err)
	}
	_ = strings.TrimSpace
}
