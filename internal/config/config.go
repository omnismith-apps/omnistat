// Package config loads omnistat's YAML configuration and environment
// (spec 001 FR-006…010). The access token is accepted from the environment
// only (constitution IV); a config file that contains one is rejected.
package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/goccy/go-yaml"
	"github.com/omnismith-apps/go-kit/omni"

	"github.com/omnismith-apps/omnistat/internal/manifest"
	"github.com/omnismith-apps/omnistat/internal/module/machineid"
)

// Environment variable names.
const (
	EnvToken     = omni.EnvToken
	EnvProjectID = omni.EnvProjectID
	EnvBaseURL   = omni.EnvBaseURL
	// EnvIdentity pins the host identity (spec 002 FR-009); wins over the file.
	EnvIdentity = "OMNISTAT_IDENTITY"
)

// DefaultPath is the config file used when none is given and it exists.
const DefaultPath = "omnistat.yaml"

// Interval bounds (spec 003 FR-003, FR-013).
const (
	DefaultPublishInterval = 60 * time.Second
	// Publish summary logging (spec 003 FR-026a).
	DefaultSummaryInterval = 15 * time.Minute
	MinSummaryInterval     = time.Minute
	MaxSummaryInterval     = 24 * time.Hour
	MinPublishInterval     = time.Second
	MaxPublishInterval     = time.Hour
	MinModuleInterval      = time.Second
	MaxModuleInterval      = 24 * time.Hour
)

// Mode is the reconciliation mode (FR-010).
type Mode string

const (
	ModeApply  Mode = "apply"
	ModeVerify Mode = "verify"
	ModeOff    Mode = "off"
)

// Settings is the validated, merged configuration.
type Settings struct {
	// Path is the config file that was read, or "" for none.
	Path      string
	Token     string
	ProjectID string
	BaseURL   string
	Mode      Mode
	Overrides manifest.Overrides
	// Modules holds explicit on/off switches (absent = module default).
	Modules map[string]bool
	// Intervals holds per-module collection intervals (absent = provider
	// default; spec 003 FR-003).
	Intervals map[string]time.Duration
	// PublishInterval is how often the daemon publishes (spec 003 FR-013).
	PublishInterval time.Duration
	HTTP            struct {
		Timeout time.Duration
		Retries int
	}
	Log struct {
		Level  string
		Format string
		// SummaryInterval is how often the daemon logs a publish summary;
		// 0 logs every publish at info (spec 003 FR-026a).
		SummaryInterval time.Duration
	}
	// Identity is the static host identity, "" for autodiscovery (spec 002).
	Identity string
	// ModuleSettings holds each module's own settings: every scalar key
	// under modules.<name> other than enabled, interval, template and
	// attributes, as a string (spec 012 FR-005). Which keys a module accepts
	// is checked against the module, not here.
	ModuleSettings map[string]map[string]string
}

// RequireAPI checks that the settings can reach the API (token and project).
func (s Settings) RequireAPI() error {
	var problems []error
	if strings.TrimSpace(s.Token) == "" {
		problems = append(problems, fmt.Errorf("access token missing: set %s", EnvToken))
	}
	if strings.TrimSpace(s.ProjectID) == "" {
		problems = append(problems, fmt.Errorf("project id missing: set %s or project_id in %s", EnvProjectID, DefaultPath))
	}
	return errors.Join(problems...)
}

// file is the YAML shape. Unknown keys are errors (strict), so typos surface.
type file struct {
	ProjectID   string `yaml:"project_id"`
	BaseURL     string `yaml:"base_url"`
	AccessToken string `yaml:"access_token"` // rejected if set; present only to name it in the error
	Schema      struct {
		Mode         string `yaml:"mode"`
		HostTemplate string `yaml:"host_template"`
	} `yaml:"schema"`
	Modules map[string]moduleFile `yaml:"modules"`
	Publish struct {
		Interval string `yaml:"interval"`
	} `yaml:"publish"`
	HTTP struct {
		Timeout string `yaml:"timeout"`
		Retries *int   `yaml:"retries"`
	} `yaml:"http"`
	Log struct {
		Level           string `yaml:"level"`
		Format          string `yaml:"format"`
		SummaryInterval string `yaml:"summary_interval"`
	} `yaml:"log"`
	Identity struct {
		Static string `yaml:"static"`
	} `yaml:"identity"`
}

type moduleFile struct {
	Enabled    *bool                    `yaml:"enabled"`
	Interval   string                   `yaml:"interval"`
	Template   string                   `yaml:"template"`
	Attributes map[string]attributeFile `yaml:"attributes"`
	// Settings are the module's own keys (spec 012 FR-005).
	Settings map[string]string `yaml:"-"`
}

// commonModuleKeys are the keys every module block may carry; any other key
// is a module setting.
var commonModuleKeys = map[string]bool{"enabled": true, "interval": true, "template": true, "attributes": true}

// UnmarshalYAML splits a module block into the common keys, decoded strictly,
// and the module's own settings, which must be scalars (spec 012 FR-005).
func (m *moduleFile) UnmarshalYAML(data []byte) error {
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return err
	}
	common := map[string]any{}
	for k, v := range raw {
		if commonModuleKeys[k] {
			common[k] = v
			continue
		}
		switch x := v.(type) {
		case string:
			m.setting(k, x)
		case bool, int, int64, uint64, float64:
			m.setting(k, fmt.Sprint(x))
		case nil:
			m.setting(k, "")
		default:
			return fmt.Errorf("%s: a module setting must be a single value, not %T", k, v)
		}
	}
	if len(common) == 0 {
		return nil
	}
	again, err := yaml.Marshal(common)
	if err != nil {
		return err
	}
	type plain moduleFile // no UnmarshalYAML: no recursion
	var p plain
	if err := yaml.UnmarshalWithOptions(again, &p, yaml.Strict()); err != nil {
		return err
	}
	p.Settings = m.Settings
	*m = moduleFile(p)
	return nil
}

func (m *moduleFile) setting(k, v string) {
	if m.Settings == nil {
		m.Settings = map[string]string{}
	}
	m.Settings[k] = v
}

type attributeFile struct {
	Slug        string `yaml:"slug"`
	Template    string `yaml:"template"`
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

// Load reads path (or DefaultPath when path is "" and it exists), exactly like
// LoadWithDefault(path, DefaultPath, getenv).
func Load(path string, getenv func(string) string) (Settings, error) {
	return LoadWithDefault(path, DefaultPath, getenv)
}

// LoadWithDefault reads path (or defaultPath when path is "" and it exists), applies
// environment overrides via getenv, validates, and returns Settings. Missing
// token/project are not errors here; see Settings.RequireAPI.
//
// defaultPath is the probe: ./omnistat.yaml for a console run, the service's own
// config file for the Windows service, whose working directory is System32 and
// must never be probed (spec 006 FR-012). "" disables the probe.
func LoadWithDefault(path, defaultPath string, getenv func(string) string) (Settings, error) {
	var s Settings
	s.Modules = map[string]bool{}
	s.Intervals = map[string]time.Duration{}
	s.PublishInterval = DefaultPublishInterval
	s.BaseURL = "https://api.omnismith.io/v1"
	s.Mode = ModeApply
	s.HTTP.Timeout = 15 * time.Second
	s.HTTP.Retries = 3
	s.Log.Level, s.Log.Format = "info", "text"
	s.Log.SummaryInterval = DefaultSummaryInterval

	var f file
	if path == "" && defaultPath != "" {
		if _, err := os.Stat(defaultPath); err == nil {
			path = defaultPath
		}
	}
	if path != "" {
		data, err := os.ReadFile(path) //nolint:gosec // operator-supplied config path
		if err != nil {
			return s, fmt.Errorf("config: %w", err)
		}
		if err := yaml.UnmarshalWithOptions(data, &f, yaml.Strict()); err != nil {
			return s, fmt.Errorf("config %s: %w", path, err)
		}
		s.Path = path
	}

	var problems []error
	add := func(format string, args ...any) { problems = append(problems, fmt.Errorf(format, args...)) }

	if f.AccessToken != "" {
		add("access_token must not be in the config file; set %s instead", EnvToken)
	}
	s.Token = getenv(EnvToken)
	s.ProjectID = f.ProjectID
	if v := getenv(EnvProjectID); v != "" {
		s.ProjectID = v
	}
	if f.BaseURL != "" {
		s.BaseURL = f.BaseURL
	}
	if v := getenv(EnvBaseURL); v != "" {
		s.BaseURL = v
	}
	if !strings.HasPrefix(s.BaseURL, "http://") && !strings.HasPrefix(s.BaseURL, "https://") {
		add("base_url %q must start with http:// or https://", s.BaseURL)
	}

	if f.Schema.Mode != "" {
		switch m := Mode(f.Schema.Mode); m {
		case ModeApply, ModeVerify, ModeOff:
			s.Mode = m
		default:
			add("schema.mode %q must be one of apply, verify, off", f.Schema.Mode)
		}
	}
	if f.Schema.HostTemplate != "" {
		if !manifest.ValidSlug(f.Schema.HostTemplate) {
			add("schema.host_template %q must match ^[a-z][a-z0-9_]*$", f.Schema.HostTemplate)
		}
		s.Overrides.HostTemplate = f.Schema.HostTemplate
	}

	if len(f.Modules) > 0 {
		s.Overrides.Modules = map[string]manifest.ModuleOverride{}
	}
	for name, mf := range f.Modules {
		if len(mf.Settings) > 0 {
			if s.ModuleSettings == nil {
				s.ModuleSettings = map[string]map[string]string{}
			}
			s.ModuleSettings[name] = mf.Settings
		}
		if mf.Enabled != nil {
			s.Modules[name] = *mf.Enabled
		}
		if mf.Interval != "" {
			if d, err := parseInterval(mf.Interval, MinModuleInterval, MaxModuleInterval); err != nil {
				add("modules.%s.interval: %v", name, err)
			} else {
				s.Intervals[name] = d
			}
		}
		// Only a block that actually remaps schema becomes an override.
		// `enabled` and `interval` are not schema, and recording them here
		// made disabling a module fail as an "override for unknown module"
		// once the module was no longer among the enabled manifests
		// (spec 001 FR-006, US-4/1).
		if mf.Template == "" && len(mf.Attributes) == 0 {
			continue
		}
		mo := manifest.ModuleOverride{Template: mf.Template}
		if len(mf.Attributes) > 0 {
			mo.Attributes = map[string]manifest.AttributeOverride{}
		}
		for key, af := range mf.Attributes {
			mo.Attributes[key] = manifest.AttributeOverride{Slug: af.Slug, Template: af.Template, Name: af.Name, Description: af.Description}
		}
		s.Overrides.Modules[name] = mo
	}

	if f.Publish.Interval != "" {
		if d, err := parseInterval(f.Publish.Interval, MinPublishInterval, MaxPublishInterval); err != nil {
			add("publish.interval: %v", err)
		} else {
			s.PublishInterval = d
		}
	}
	if f.HTTP.Timeout != "" {
		d, err := time.ParseDuration(f.HTTP.Timeout)
		switch {
		case err != nil:
			add("http.timeout %q: %v", f.HTTP.Timeout, err)
		case d <= 0:
			add("http.timeout must be positive, got %s", d)
		default:
			s.HTTP.Timeout = d
		}
	}
	if f.HTTP.Retries != nil {
		if *f.HTTP.Retries < 0 {
			add("http.retries must be >= 0, got %d", *f.HTTP.Retries)
		} else {
			s.HTTP.Retries = *f.HTTP.Retries
		}
	}
	if f.Log.Level != "" {
		switch f.Log.Level {
		case "debug", "info", "warn", "error":
			s.Log.Level = f.Log.Level
		default:
			add("log.level %q must be one of debug, info, warn, error", f.Log.Level)
		}
	}
	if v := f.Log.SummaryInterval; v != "" {
		if d, err := time.ParseDuration(v); err == nil && d == 0 {
			s.Log.SummaryInterval = 0
		} else if d, err := parseInterval(v, MinSummaryInterval, MaxSummaryInterval); err != nil {
			add("log.summary_interval: %v (or 0 to log every publish)", err)
		} else {
			s.Log.SummaryInterval = d
		}
	}
	if f.Log.Format != "" {
		switch f.Log.Format {
		case "text", "json":
			s.Log.Format = f.Log.Format
		default:
			add("log.format %q must be text or json", f.Log.Format)
		}
	}
	s.Identity = strings.TrimSpace(f.Identity.Static)
	if v := strings.TrimSpace(getenv(EnvIdentity)); v != "" {
		s.Identity = v
	}
	if s.Identity != "" {
		if err := machineid.ValidateStatic(s.Identity); err != nil {
			add("identity: %v", err)
		}
	} else if f.Identity.Static != "" || getenv(EnvIdentity) != "" {
		add("identity: static identity is set but empty or whitespace")
	}
	if err := errors.Join(problems...); err != nil {
		return s, fmt.Errorf("config: %w", err)
	}
	return s, nil
}

// parseInterval parses a duration and checks it against [lo, hi].
func parseInterval(v string, lo, hi time.Duration) (time.Duration, error) {
	d, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("%q: %w", v, err)
	}
	if d < lo || d > hi {
		return 0, fmt.Errorf("%s is outside %s…%s", d, lo, hi)
	}
	return d, nil
}
