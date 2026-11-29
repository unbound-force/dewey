package embed

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// DefaultOllamaEndpoint is the default Ollama API endpoint.
// All code referencing the default endpoint should use this constant
// instead of hardcoding the URL string.
const DefaultOllamaEndpoint = "http://localhost:11434"

// DefaultMaxChunkChars is the default maximum number of characters per
// embedding chunk. Used when no config file or environment variable
// specifies a value.
const DefaultMaxChunkChars = 12288

// ResolveOllamaEndpoint resolves the Ollama endpoint from environment
// variables with the following precedence (highest to lowest):
//  1. DEWEY_EMBEDDING_ENDPOINT (app-specific override)
//  2. OLLAMA_HOST (ecosystem standard)
//  3. DefaultOllamaEndpoint constant
//
// If the resolved value has no URL scheme (no "://"), "http://" is prepended.
// Empty strings are treated as unset.
func ResolveOllamaEndpoint() string {
	if ep := os.Getenv("DEWEY_EMBEDDING_ENDPOINT"); ep != "" {
		return normalizeEndpoint(ep)
	}
	return resolveOllamaHostFallback()
}

// resolveOllamaHostFallback resolves the Ollama endpoint from the
// ecosystem-standard OLLAMA_HOST env var, falling back to the default.
// This is used when DEWEY_EMBEDDING_ENDPOINT is not set and config.yaml
// does not provide an endpoint.
func resolveOllamaHostFallback() string {
	if host := os.Getenv("OLLAMA_HOST"); host != "" {
		return normalizeEndpoint(host)
	}
	return DefaultOllamaEndpoint
}

// normalizeEndpoint prepends "http://" if the endpoint has no URL scheme.
func normalizeEndpoint(ep string) string {
	if !strings.Contains(ep, "://") {
		return "http://" + ep
	}
	return ep
}

// globalConfigDir returns the path to the global dewey config directory.
// Uses $XDG_CONFIG_HOME/dewey if set, otherwise ~/.config/dewey.
func globalConfigDir() string {
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		return filepath.Join(xdg, "dewey")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "dewey")
}

// GlobalConfigDir returns the global dewey config directory —
// $XDG_CONFIG_HOME/dewey when XDG_CONFIG_HOME is set, else
// ~/.config/dewey — or "" when the home directory cannot be resolved.
// Other config readers (the distill grouping calibration) use it so the
// global config.yaml resolves identically everywhere.
func GlobalConfigDir() string {
	return globalConfigDir()
}

// configFile represents the structure of config.yaml
// relevant to embedding configuration.
type configFile struct {
	Embedding struct {
		Provider      string `yaml:"provider"`
		Model         string `yaml:"model"`
		Endpoint      string `yaml:"endpoint"`
		Project       string `yaml:"project"`
		Region        string `yaml:"region"`
		MaxChunkChars int    `yaml:"max_chunk_chars"`
		// APIKey is parsed only to warn that it is ignored: keys are
		// environment-only (FR-006, FR-024). It never reaches ProviderConfig.
		APIKey string `yaml:"api_key"`
	} `yaml:"embedding"`
}

// HasAPIKeyField reports whether an embedding.api_key field appears in
// the per-vault or global config.yaml. The field is ignored by design
// (FR-006); startup and dewey doctor warn about it (FR-024).
//
// The probe is embedding-only: synthesis honors synthesis.api_key (the
// llm package reads it directly), so no synthesis-side counterpart
// exists. Spec 016's configuration-independence decision keeps embed
// and llm decoupled.
func HasAPIKeyField(deweyDir string) bool {
	if cfg := readConfigFile(deweyDir); cfg != nil && cfg.Embedding.APIKey != "" {
		return true
	}
	if cfg := readConfigFile(globalConfigDir()); cfg != nil && cfg.Embedding.APIKey != "" {
		return true
	}
	return false
}

// readConfigFile attempts to parse a config.yaml at the given directory.
// Returns nil if the file doesn't exist or can't be parsed.
func readConfigFile(dir string) *configFile {
	if dir == "" {
		return nil
	}
	data, err := os.ReadFile(filepath.Join(dir, "config.yaml"))
	if err != nil {
		return nil
	}
	var cfg configFile
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		embedLogger.Warn("failed to parse config.yaml, using defaults", "path", filepath.Join(dir, "config.yaml"), "err", err)
		return nil
	}
	return &cfg
}

// ReadEmbeddingConfig reads the embedding provider configuration.
//
// Endpoint precedence (highest to lowest):
//  1. DEWEY_EMBEDDING_ENDPOINT env var (app-specific override — always wins)
//  2. Per-vault config: {deweyDir}/config.yaml embedding.endpoint
//  3. Global config: ~/.config/dewey/config.yaml embedding.endpoint
//  4. OLLAMA_HOST env var (Ollama only — ecosystem standard fallback)
//  5. DefaultOllamaEndpoint constant (Ollama only)
//
// For provider "openai-compatible" tiers 4 and 5 do not apply: the
// endpoint must come from the env var or config.yaml, and an empty
// gateway endpoint is left empty so the factory reports the missing
// field (FR-009, FR-022).
func ReadEmbeddingConfig(deweyDir string) ProviderConfig {
	// Try per-vault config first, then global.
	cfg := readConfigFile(deweyDir)
	if cfg == nil || (cfg.Embedding.Provider == "" && cfg.Embedding.Model == "") {
		cfg = readConfigFile(globalConfigDir())
	}

	if cfg == nil {
		return embedConfigFromEnv()
	}

	pc := ProviderConfig{
		Provider:      cfg.Embedding.Provider,
		Model:         cfg.Embedding.Model,
		Endpoint:      cfg.Embedding.Endpoint,
		Project:       cfg.Embedding.Project,
		Region:        cfg.Embedding.Region,
		MaxChunkChars: cfg.Embedding.MaxChunkChars,
	}

	// Environment variables override config file values (existing behavior).
	if envModel := os.Getenv("DEWEY_EMBEDDING_MODEL"); envModel != "" {
		pc.Model = envModel
	}
	// DEWEY_EMBEDDING_ENDPOINT always overrides config.yaml.
	if envEndpoint := os.Getenv("DEWEY_EMBEDDING_ENDPOINT"); envEndpoint != "" {
		pc.Endpoint = envEndpoint
	}

	// DEWEY_CHUNK_MAX_CHARS env var overrides config file value.
	if envChunk := resolveMaxChunkChars(); envChunk > 0 {
		pc.MaxChunkChars = envChunk
	}

	// Default MaxChunkChars if neither config file nor env var set it,
	// or if config file specified a non-positive value.
	if pc.MaxChunkChars <= 0 {
		pc.MaxChunkChars = DefaultMaxChunkChars
	}

	// If no endpoint was set by config.yaml or DEWEY_EMBEDDING_ENDPOINT,
	// fall back to the OLLAMA_HOST env var chain (OLLAMA_HOST > default).
	// Gateway endpoints have no ecosystem or localhost default (FR-022).
	// DEWEY_EMBEDDING_ENDPOINT was already checked above, so skip it here.
	if pc.Endpoint == "" && pc.Provider != "openai-compatible" {
		pc.Endpoint = resolveOllamaHostFallback()
	}

	// Default provider to ollama if not specified.
	if pc.Provider == "" {
		pc.Provider = "ollama"
	}

	return pc
}

// resolveMaxChunkChars parses DEWEY_CHUNK_MAX_CHARS from the environment.
// Returns the parsed value if valid (positive integer), or 0 if unset.
// Invalid values (non-numeric, zero, negative) log a warning and return DefaultMaxChunkChars.
func resolveMaxChunkChars() int {
	envChunk := os.Getenv("DEWEY_CHUNK_MAX_CHARS")
	if envChunk == "" {
		return 0 // signal: not set by env
	}
	if v, err := strconv.Atoi(envChunk); err != nil || v <= 0 {
		embedLogger.Warn("invalid DEWEY_CHUNK_MAX_CHARS, using default", "value", envChunk, "default", DefaultMaxChunkChars)
		return DefaultMaxChunkChars
	} else {
		return v
	}
}

// embedConfigFromEnv builds an embedding config from environment variables.
// Uses ResolveOllamaEndpoint() for the endpoint fallback chain.
func embedConfigFromEnv() ProviderConfig {
	model := os.Getenv("DEWEY_EMBEDDING_MODEL")
	if model == "" {
		// TODO(#53): Update to granite-embedding-small-english-r2 (or Ollama
		// equivalent) once the R2 model is published to Ollama's library.
		// See: https://github.com/unbound-force/dewey/issues/53
		model = "granite-embedding:30m"
	}

	maxChunk := resolveMaxChunkChars()
	if maxChunk <= 0 {
		maxChunk = DefaultMaxChunkChars
	}

	return ProviderConfig{
		Provider:      "ollama",
		Model:         model,
		Endpoint:      ResolveOllamaEndpoint(),
		MaxChunkChars: maxChunk,
	}
}
