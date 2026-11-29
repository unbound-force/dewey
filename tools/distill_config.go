package tools

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/charmbracelet/log"
	"gopkg.in/yaml.v3"

	"github.com/unbound-force/dewey/v3/embed"
)

// distillConfigLogger reports invalid distill config values (per-file
// logger convention).
var distillConfigLogger = log.NewWithOptions(os.Stderr, log.Options{
	Prefix:          "dewey/distill-config",
	ReportTimestamp: true,
	TimeFormat:      "2006-01-02T15:04:05.000Z07:00",
})

// Grouping-parameter sources recorded in DistillGroupingConfig: a value
// either came from a config.yaml (the per-vault or global file's path)
// or fell back to the built-in default.
const (
	// groupingSourceDefault marks a value that fell back to the
	// built-in default (absent everywhere, or invalid where set).
	groupingSourceDefault = "default"
)

// distillConfigFile is the subset of config.yaml the distill grouping
// reads. Pointers distinguish "absent" from an explicit zero, which
// matters for tie_margin where 0 (exact ties only) is a valid value.
type distillConfigFile struct {
	Distill struct {
		SimilarityThreshold *float64 `yaml:"similarity_threshold"`
		TieMargin           *float64 `yaml:"tie_margin"`
	} `yaml:"distill"`
}

// DistillGroupingConfig is the resolved distill grouping calibration:
// the embedding-cosine threshold an assignment must clear and the tie
// margin within which the top two candidates tie. Both depend on how the
// configured embedding model spreads similarities, so they need
// recalibrating whenever the embedding model changes.
type DistillGroupingConfig struct {
	// SimilarityThreshold is the minimum cosine similarity for an
	// embedding assignment, in (0,1).
	SimilarityThreshold float64 `json:"similarity_threshold"`
	// TieMargin is the similarity window within which the top two
	// candidates tie, in [0,0.5).
	TieMargin float64 `json:"tie_margin"`
	// SimilarityThresholdSource names where SimilarityThreshold came
	// from: a config.yaml path, or "default".
	SimilarityThresholdSource string `json:"similarity_threshold_source"`
	// TieMarginSource names where TieMargin came from: a config.yaml
	// path, or "default".
	TieMarginSource string `json:"tie_margin_source"`
	// Warnings lists invalid configured values that fell back to the
	// default, one human-readable line each.
	Warnings []string `json:"warnings,omitempty"`
}

// ReadDistillGroupingConfig resolves the distill grouping calibration
// from the `distill:` section of config.yaml with the same file
// precedence as the embedding settings: the per-vault
// {deweyDir}/config.yaml first, then the global
// $XDG_CONFIG_HOME/dewey/config.yaml (or ~/.config/dewey/config.yaml).
// Each field resolves independently, so a vault can override one value
// and inherit the other. An invalid value (threshold outside (0,1),
// margin outside [0,0.5)) is logged as a warning and falls back to the
// default — it does not fall through to a lower-precedence file.
func ReadDistillGroupingConfig(deweyDir string) DistillGroupingConfig {
	cfg := ResolveDistillGroupingConfig(deweyDir)
	for _, w := range cfg.Warnings {
		distillConfigLogger.Warn("invalid distill config value, using default", "detail", w)
	}
	return cfg
}

// ResolveDistillGroupingConfig resolves the calibration exactly as
// ReadDistillGroupingConfig does but without logging: invalid values are
// reported only in the result's Warnings. `dewey doctor` uses it to
// render warnings as checks instead of log lines.
func ResolveDistillGroupingConfig(deweyDir string) DistillGroupingConfig {
	return resolveDistillGroupingConfig(deweyDir, embed.GlobalConfigDir())
}

// resolveDistillGroupingConfig is ReadDistillGroupingConfig's pure core
// over explicit per-vault and global config directories (either may be
// empty). It never logs; warnings are returned in the result.
func resolveDistillGroupingConfig(vaultDir, globalDir string) DistillGroupingConfig {
	cfg := DistillGroupingConfig{
		SimilarityThreshold:       defaultSimilarityThreshold,
		TieMargin:                 defaultTieMargin,
		SimilarityThresholdSource: groupingSourceDefault,
		TieMarginSource:           groupingSourceDefault,
	}
	var thresholdSet, marginSet bool
	for _, dir := range []string{vaultDir, globalDir} {
		path, file := readDistillConfigFile(dir)
		if file == nil {
			continue
		}
		if v := file.Distill.SimilarityThreshold; v != nil && !thresholdSet {
			thresholdSet = true
			if *v > 0 && *v < 1 {
				cfg.SimilarityThreshold, cfg.SimilarityThresholdSource = *v, path
			} else {
				cfg.Warnings = append(cfg.Warnings, fmt.Sprintf(
					"%s: distill.similarity_threshold %v is outside (0,1); using default %v",
					path, *v, defaultSimilarityThreshold))
			}
		}
		if v := file.Distill.TieMargin; v != nil && !marginSet {
			marginSet = true
			if *v >= 0 && *v < 0.5 {
				cfg.TieMargin, cfg.TieMarginSource = *v, path
			} else {
				cfg.Warnings = append(cfg.Warnings, fmt.Sprintf(
					"%s: distill.tie_margin %v is outside [0,0.5); using default %v",
					path, *v, defaultTieMargin))
			}
		}
	}
	return cfg
}

// readDistillConfigFile parses {dir}/config.yaml's distill section,
// returning the file path and the parsed file, or nil when the directory
// is empty or the file is missing or unparseable (the embedding reader
// already warns about unparseable config files).
func readDistillConfigFile(dir string) (string, *distillConfigFile) {
	if dir == "" {
		return "", nil
	}
	path := filepath.Join(dir, "config.yaml")
	data, err := os.ReadFile(path)
	if err != nil {
		return "", nil
	}
	var file distillConfigFile
	if err := yaml.Unmarshal(data, &file); err != nil {
		return "", nil
	}
	return path, &file
}

// apply copies the calibration into opts. A configured tie margin of 0
// maps to exactTieMargin, because GroupOptions reads a zero TieMargin as
// "use the default".
func (c DistillGroupingConfig) apply(opts *GroupOptions) {
	opts.SimilarityThreshold = c.SimilarityThreshold
	opts.TieMargin = c.TieMargin
	if c.TieMargin == 0 {
		opts.TieMargin = exactTieMargin
	}
}
