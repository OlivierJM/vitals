package config

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

// Config is the top-level configuration for vitals.
type Config struct {
	Servers   []ServerConfig `yaml:"servers"`
	LLM       LLMConfig      `yaml:"llm"`
	Defaults  Defaults       `yaml:"defaults"`
	SkillsDir string         `yaml:"skills_dir"`
}

// ServerConfig defines a remote server to connect to.
type ServerConfig struct {
	Name     string   `yaml:"name"`
	Host     string   `yaml:"host"`
	Port     int      `yaml:"port"`
	User     string   `yaml:"user"`
	AuthType string   `yaml:"auth_type"`
	Password string   `yaml:"password"`
	KeyPath  string   `yaml:"key_path"`
	Tags     []string `yaml:"tags"`
}

// LLMConfig defines the LLM provider settings.
type LLMConfig struct {
	Provider string `yaml:"provider"`
	Model    string `yaml:"model"`
	APIKey   string `yaml:"api_key"`
	BaseURL  string `yaml:"base_url"`
}

// Defaults holds default CLI options.
type Defaults struct {
	Output string   `yaml:"output"`
	Skills []string `yaml:"skills"`
}

// envVarPattern matches ${VAR_NAME} for environment variable expansion.
var envVarPattern = regexp.MustCompile(`\$\{([^}]+)\}`)

// Load reads a YAML config file and returns a Config.
// Environment variables in the form ${VAR_NAME} are expanded.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file %s: %w", path, err)
	}

	// Expand environment variables
	expanded := expandEnvVars(string(data))

	var cfg Config
	if err := yaml.Unmarshal([]byte(expanded), &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config file %s: %w", path, err)
	}

	// Apply defaults
	if cfg.Defaults.Output == "" {
		cfg.Defaults.Output = "table"
	}
	if cfg.SkillsDir == "" {
		home, _ := os.UserHomeDir()
		cfg.SkillsDir = filepath.Join(home, ".vitals", "skills")
	} else {
		cfg.SkillsDir = expandTilde(cfg.SkillsDir)
	}
	for i := range cfg.Servers {
		if cfg.Servers[i].Port == 0 {
			cfg.Servers[i].Port = 22
		}
		cfg.Servers[i].KeyPath = expandTilde(cfg.Servers[i].KeyPath)
	}

	return &cfg, nil
}

// DefaultPath returns the default config file path (~/.vitals.yaml).
func DefaultPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".vitals.yaml")
}

// FindConfig looks for the config file at the default path.
// Returns the path and true if found, or empty string and false if not.
func FindConfig() (string, bool) {
	path := DefaultPath()
	if _, err := os.Stat(path); err == nil {
		return path, true
	}
	return "", false
}

// SampleConfig returns a sample YAML config string.
func SampleConfig() string {
	return strings.TrimSpace(`
# Vitals configuration
# Place this file at ~/.vitals.yaml

servers:
  - name: prod-web-1
    host: 192.168.1.10
    port: 22
    user: deploy
    auth_type: key            # "password", "key", "agent"
    key_path: ~/.ssh/id_rsa
    tags: [production, web]

  - name: staging-db
    host: 10.0.0.5
    user: admin
    auth_type: password
    password: ${DB_SERVER_PASSWORD}  # env var expansion

llm:
  provider: anthropic         # "anthropic", "openai", "gemini"
  model: claude-sonnet-4-5-20250929
  api_key: ${ANTHROPIC_API_KEY}
  # For OpenAI-compatible (DO Gradient, etc.):
  # base_url: https://api.digitalocean.com/v1

defaults:
  output: table               # "table", "json"
  skills: [metrics]           # default skills to run

skills_dir: ~/.vitals/skills  # where custom markdown skills live
`) + "\n"
}

// ServersByName returns servers matching the given names.
// If names is empty, returns all servers.
func (c *Config) ServersByName(names ...string) []ServerConfig {
	if len(names) == 0 {
		return c.Servers
	}
	nameSet := make(map[string]bool, len(names))
	for _, n := range names {
		nameSet[n] = true
	}
	var result []ServerConfig
	for _, s := range c.Servers {
		if nameSet[s.Name] {
			result = append(result, s)
		}
	}
	return result
}

// ToProviderMap converts a ServerConfig to a map[string]string for provider factories.
func (s *ServerConfig) ToProviderMap() map[string]string {
	m := map[string]string{
		"name":      s.Name,
		"host":      s.Host,
		"port":      fmt.Sprintf("%d", s.Port),
		"user":      s.User,
		"auth_type": s.AuthType,
	}
	if s.Password != "" {
		m["password"] = s.Password
	}
	if s.KeyPath != "" {
		m["key_path"] = s.KeyPath
	}
	return m
}

func expandEnvVars(s string) string {
	return envVarPattern.ReplaceAllStringFunc(s, func(match string) string {
		varName := match[2 : len(match)-1] // strip ${ and }
		if val, ok := os.LookupEnv(varName); ok {
			return val
		}
		return match // leave unexpanded if not set
	})
}

func expandTilde(path string) string {
	if strings.HasPrefix(path, "~/") {
		home, _ := os.UserHomeDir()
		return filepath.Join(home, path[2:])
	}
	return path
}
