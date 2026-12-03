package config

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"wol/internal/wol"
)

// EnvConfigPath is the environment variable used to override the default config file path.
const EnvConfigPath = "WOL_CONFIG"

// Target represents a single Wake-on-LAN host entry.
type Target struct {
	MAC         string
	Port        int
	Broadcast   string
	Interface   string
	Description string
}

// Config holds all configured Wake-on-LAN targets.
type Config struct {
	Targets map[string]Target
}

// New returns an initialized empty Config.
func New() *Config {
	return &Config{
		Targets: make(map[string]Target),
	}
}

// DefaultPath returns the default configuration file path.
// On Windows, os.UserConfigDir resolves to %APPDATA%.
func DefaultPath() (string, error) {
	if envPath := strings.TrimSpace(os.Getenv(EnvConfigPath)); envPath != "" {
		return envPath, nil
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("resolve user config directory: %w", err)
	}
	return filepath.Join(base, "wol", "config.toml"), nil
}

// Load reads and parses a TOML config file.
// If the file does not exist, an empty Config is returned without error.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return New(), nil
		}
		return nil, fmt.Errorf("read config %q: %w", path, err)
	}
	return Parse(string(data))
}

// Parse parses a TOML string into a Config.
func Parse(content string) (*Config, error) {
	cfg := New()
	scanner := bufio.NewScanner(strings.NewReader(content))

	var currentName string
	inTarget := false
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(stripComment(scanner.Text()))
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "[") {
			if !strings.HasSuffix(line, "]") {
				return nil, fmt.Errorf("config line %d: unclosed table header", lineNum)
			}
			header := strings.TrimSpace(line[1 : len(line)-1])
			name, err := parseTargetHeader(header)
			if err != nil {
				return nil, fmt.Errorf("config line %d: %w", lineNum, err)
			}
			currentName = name
			inTarget = true
			if _, exists := cfg.Targets[currentName]; !exists {
				cfg.Targets[currentName] = Target{
					Port:      wol.DefaultPort,
					Broadcast: wol.DefaultBroadcast,
				}
			}
			continue
		}

		if !inTarget {
			return nil, fmt.Errorf("config line %d: key-value pair outside of [targets.<name>] section", lineNum)
		}

		eqIdx := strings.IndexByte(line, '=')
		if eqIdx < 0 {
			return nil, fmt.Errorf("config line %d: expected key = value", lineNum)
		}

		key := strings.TrimSpace(line[:eqIdx])
		rawVal := strings.TrimSpace(line[eqIdx+1:])

		t := cfg.Targets[currentName]
		switch key {
		case "mac":
			v, err := parseTOMLString(rawVal)
			if err != nil {
				return nil, fmt.Errorf("config line %d (mac): %w", lineNum, err)
			}
			t.MAC = v
		case "broadcast":
			v, err := parseTOMLString(rawVal)
			if err != nil {
				return nil, fmt.Errorf("config line %d (broadcast): %w", lineNum, err)
			}
			t.Broadcast = v
		case "interface":
			v, err := parseTOMLString(rawVal)
			if err != nil {
				return nil, fmt.Errorf("config line %d (interface): %w", lineNum, err)
			}
			t.Interface = v
		case "description":
			v, err := parseTOMLString(rawVal)
			if err != nil {
				return nil, fmt.Errorf("config line %d (description): %w", lineNum, err)
			}
			t.Description = v
		case "port":
			n, err := strconv.Atoi(rawVal)
			if err != nil {
				return nil, fmt.Errorf("config line %d (port): invalid integer %q", lineNum, rawVal)
			}
			t.Port = n
		default:
			return nil, fmt.Errorf("config line %d: unknown key %q", lineNum, key)
		}
		cfg.Targets[currentName] = t
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("scan config: %w", err)
	}

	// Apply defaults if omitted or cleared
	for name, t := range cfg.Targets {
		if t.Port == 0 {
			t.Port = wol.DefaultPort
		}
		if strings.TrimSpace(t.Broadcast) == "" {
			t.Broadcast = wol.DefaultBroadcast
		}
		cfg.Targets[name] = t
	}

	return cfg, nil
}

// Save writes cfg to path in TOML format, creating parent directories as needed.
func Save(path string, cfg *Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create config directory %q: %w", dir, err)
	}

	content := Format(cfg)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		return fmt.Errorf("write config %q: %w", path, err)
	}
	return nil
}

// Format renders cfg as a deterministic TOML string.
func Format(cfg *Config) string {
	names := make([]string, 0, len(cfg.Targets))
	for name := range cfg.Targets {
		names = append(names, name)
	}
	sort.Strings(names)

	var b strings.Builder
	b.WriteString("# Wake-on-LAN targets configuration\n")
	for _, name := range names {
		t := cfg.Targets[name]
		port := t.Port
		if port == 0 {
			port = wol.DefaultPort
		}
		broadcast := t.Broadcast
		if strings.TrimSpace(broadcast) == "" {
			broadcast = wol.DefaultBroadcast
		}

		b.WriteString("\n[targets.")
		b.WriteString(formatTOMLKey(name))
		b.WriteString("]\n")
		fmt.Fprintf(&b, "mac = %s\n", strconv.Quote(t.MAC))
		fmt.Fprintf(&b, "port = %d\n", port)
		fmt.Fprintf(&b, "broadcast = %s\n", strconv.Quote(broadcast))
		if t.Interface != "" {
			fmt.Fprintf(&b, "interface = %s\n", strconv.Quote(t.Interface))
		}
		if t.Description != "" {
			fmt.Fprintf(&b, "description = %s\n", strconv.Quote(t.Description))
		}
	}
	return b.String()
}

// SortedNames returns all configured target names in ascending order.
func (c *Config) SortedNames() []string {
	names := make([]string, 0, len(c.Targets))
	for name := range c.Targets {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func stripComment(line string) string {
	inDouble := false
	inSingle := false
	escaped := false

	for i := 0; i < len(line); i++ {
		ch := line[i]
		if escaped {
			escaped = false
			continue
		}
		if inDouble {
			if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inDouble = false
			}
			continue
		}
		if inSingle {
			if ch == '\'' {
				inSingle = false
			}
			continue
		}
		switch ch {
		case '"':
			inDouble = true
		case '\'':
			inSingle = true
		case '#':
			return line[:i]
		}
	}
	return line
}

func parseTargetHeader(header string) (string, error) {
	if !strings.HasPrefix(header, "targets.") {
		return "", fmt.Errorf("unsupported table [%s]: expected [targets.<name>]", header)
	}
	rawKey := strings.TrimSpace(strings.TrimPrefix(header, "targets."))
	if rawKey == "" {
		return "", fmt.Errorf("empty target name in table header")
	}
	if strings.HasPrefix(rawKey, "\"") || strings.HasPrefix(rawKey, "'") {
		name, err := parseTOMLString(rawKey)
		if err != nil {
			return "", fmt.Errorf("invalid quoted target name: %w", err)
		}
		if name == "" {
			return "", fmt.Errorf("empty target name in table header")
		}
		return name, nil
	}
	if !isBareKey(rawKey) {
		return "", fmt.Errorf("invalid target name %q in table header (quote names with special characters)", rawKey)
	}
	return rawKey, nil
}

func parseTOMLString(raw string) (string, error) {
	if len(raw) < 2 {
		return "", fmt.Errorf("expected quoted string, got %q", raw)
	}
	if raw[0] == '"' && raw[len(raw)-1] == '"' {
		s, err := strconv.Unquote(raw)
		if err != nil {
			return "", fmt.Errorf("invalid double-quoted string: %w", err)
		}
		return s, nil
	}
	if raw[0] == '\'' && raw[len(raw)-1] == '\'' {
		return raw[1 : len(raw)-1], nil
	}
	return "", fmt.Errorf("expected quoted string, got %q", raw)
}

func formatTOMLKey(key string) string {
	if isBareKey(key) {
		return key
	}
	return strconv.Quote(key)
}

func isBareKey(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		ch := s[i]
		ok := (ch >= 'a' && ch <= 'z') ||
			(ch >= 'A' && ch <= 'Z') ||
			(ch >= '0' && ch <= '9') ||
			ch == '_' || ch == '-'
		if !ok {
			return false
		}
	}
	return true
}
