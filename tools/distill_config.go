package tools

import (
	"fmt"
	"math"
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
	// defaultMinThemeSize defers no new theme: every theme opens a
	// rolling PR, whatever its size (the behavior before
	// distill.min_theme_size existed).
	defaultMinThemeSize = 1
	// maxMinThemeSize bounds min_theme_size so the float-to-int
	// conversion is always exact; no real theme threshold comes close.
	maxMinThemeSize = 10000
	// maxMaxNewPerTheme bounds max_new_per_theme the same way.
	maxMaxNewPerTheme = 10000
	// DistillMergeHuman leaves every distill PR to a person: it carries
	// the human-gate label, which tooling never approves or merges.
	DistillMergeHuman = "human"
	// DistillMergeAuto lets tooling merge distill PRs (#357): no
	// human-gate label; a PR whose citation audit fails carries hold.
	DistillMergeAuto = "auto"
	// defaultAuditSample is how many new cited sentences per theme the
	// citation audit judges (#357).
	defaultAuditSample = 4
	// maxAuditSample bounds audit_sample like the other counts.
	maxAuditSample = 1000
)

// distillConfigFile is the subset of config.yaml the distill grouping
// reads. Pointers distinguish "absent" from an explicit zero, which
// matters for tie_margin where 0 (exact ties only) is a valid value.
type distillConfigFile struct {
	Distill struct {
		SimilarityThreshold *float64 `yaml:"similarity_threshold"`
		TieMargin           *float64 `yaml:"tie_margin"`
		// MinThemeSize is read as a number and checked for being a whole
		// number, so a fractional value warns instead of failing the
		// decode and silently dropping the whole distill section.
		MinThemeSize *float64 `yaml:"min_theme_size"`
		// MaxNewPerTheme is read as a number for the same reason.
		MaxNewPerTheme *float64 `yaml:"max_new_per_theme"`
		// Merge is "human" or "auto" (#357).
		Merge *string `yaml:"merge"`
		// AuditSample is read as a number for the same reason as
		// MinThemeSize.
		AuditSample *float64 `yaml:"audit_sample"`
	} `yaml:"distill"`
}

// DistillGroupingConfig is the resolved distill grouping calibration:
// the embedding-cosine threshold an assignment must clear, the tie
// margin within which the top two candidates tie, and the minimum size a
// new theme needs to open a rolling PR. The threshold and margin depend
// on how the configured embedding model spreads similarities, so they
// need recalibrating whenever the embedding model changes.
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
	// MinThemeSize is the fewest members a new theme (one with no
	// existing compiled article) needs to open a rolling PR; smaller new
	// themes are deferred and their learnings stay in scope for a later
	// run. 1 (the default) defers nothing.
	MinThemeSize int `json:"min_theme_size"`
	// MinThemeSizeSource names where MinThemeSize came from: a
	// config.yaml path, or "default".
	MinThemeSizeSource string `json:"min_theme_size_source"`
	// MaxNewPerTheme caps how many new learnings one run synthesizes
	// into a theme's article; the rest stay in scope for a later run
	// (#328).
	MaxNewPerTheme int `json:"max_new_per_theme"`
	// MaxNewPerThemeSource names where MaxNewPerTheme came from: a
	// config.yaml path, or "default".
	MaxNewPerThemeSource string `json:"max_new_per_theme_source"`
	// Merge is DistillMergeHuman (the default: a person merges every
	// distill PR) or DistillMergeAuto (tooling merges a PR whose
	// citation audit passed) (#357).
	Merge string `json:"merge"`
	// MergeSource names where Merge came from: a config.yaml path, or
	// "default".
	MergeSource string `json:"merge_source"`
	// AuditSample is how many new cited sentences per theme the citation
	// audit judges; 0 turns the audit off, which auto merge refuses.
	AuditSample int `json:"audit_sample"`
	// AuditSampleSource names where AuditSample came from: a config.yaml
	// path, or "default".
	AuditSampleSource string `json:"audit_sample_source"`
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
// margin outside [0,0.5), min_theme_size not a whole number from 1 to
// 10000) is logged as a warning and falls back to the default — it does
// not fall through to a lower-precedence file. Each of the three fields
// (similarity_threshold, tie_margin, min_theme_size) resolves this way.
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
		MinThemeSize:              defaultMinThemeSize,
		MinThemeSizeSource:        groupingSourceDefault,
		MaxNewPerTheme:            defaultMaxNewPerTheme,
		MaxNewPerThemeSource:      groupingSourceDefault,
		Merge:                     DistillMergeHuman,
		MergeSource:               groupingSourceDefault,
		AuditSample:               defaultAuditSample,
		AuditSampleSource:         groupingSourceDefault,
	}
	var set distillFieldSet
	for _, dir := range []string{vaultDir, globalDir} {
		path, file := readDistillConfigFile(dir)
		if file == nil {
			continue
		}
		// Each field takes the first file that sets it, valid or not:
		// an invalid value falls back to the default rather than
		// through to a lower-precedence file.
		cfg.applyFile(path, file, &set)
	}
	cfg.guardAutoMerge()
	return cfg
}

// distillFieldSet records which distill fields have already taken a
// value, so a lower-precedence config file cannot override them.
type distillFieldSet struct {
	threshold bool
	margin    bool
	minSize   bool
	maxNew    bool
	merge     bool
	audit     bool
}

// applyFile applies each field file sets that no earlier file did,
// keeping resolveDistillGroupingConfig below the CRAP threshold
// (002-quality-ratchets).
func (c *DistillGroupingConfig) applyFile(path string, file *distillConfigFile, set *distillFieldSet) {
	if v := file.Distill.SimilarityThreshold; v != nil && !set.threshold {
		set.threshold = true
		c.setThreshold(path, *v)
	}
	if v := file.Distill.TieMargin; v != nil && !set.margin {
		set.margin = true
		c.setTieMargin(path, *v)
	}
	if v := file.Distill.MinThemeSize; v != nil && !set.minSize {
		set.minSize = true
		c.setMinThemeSize(path, *v)
	}
	if v := file.Distill.MaxNewPerTheme; v != nil && !set.maxNew {
		set.maxNew = true
		c.setMaxNewPerTheme(path, *v)
	}
	if v := file.Distill.Merge; v != nil && !set.merge {
		set.merge = true
		c.setMerge(path, *v)
	}
	if v := file.Distill.AuditSample; v != nil && !set.audit {
		set.audit = true
		c.setAuditSample(path, *v)
	}
}

// setMerge takes a configured merge mode from path, or warns and keeps
// the default (human) when it is neither "human" nor "auto".
func (c *DistillGroupingConfig) setMerge(path, v string) {
	switch v {
	case DistillMergeHuman, DistillMergeAuto:
		c.Merge, c.MergeSource = v, path
		return
	}
	c.Warnings = append(c.Warnings, fmt.Sprintf(
		"%s: distill.merge %q is neither %q nor %q; using default %q",
		path, v, DistillMergeHuman, DistillMergeAuto, DistillMergeHuman))
}

// setAuditSample takes a configured audit_sample from path, or warns and
// keeps the default when it is not a whole number from 0 to
// maxAuditSample.
func (c *DistillGroupingConfig) setAuditSample(path string, v float64) {
	if v >= 0 && v <= maxAuditSample && v == math.Trunc(v) {
		c.AuditSample, c.AuditSampleSource = int(v), path
		return
	}
	c.Warnings = append(c.Warnings, fmt.Sprintf(
		"%s: distill.audit_sample %v is not a whole number from 0 to %d; using default %v",
		path, v, maxAuditSample, defaultAuditSample))
}

// guardAutoMerge keeps auto merge behind its gate: with the audit turned
// off (audit_sample 0) nothing would ever hold a PR, so the mode falls
// back to human with a warning (#357).
func (c *DistillGroupingConfig) guardAutoMerge() {
	if c.Merge != DistillMergeAuto || c.AuditSample > 0 {
		return
	}
	c.Warnings = append(c.Warnings, fmt.Sprintf(
		"%s: distill.merge %q needs the citation audit, but distill.audit_sample is 0; using %q",
		c.MergeSource, DistillMergeAuto, DistillMergeHuman))
	c.Merge, c.MergeSource = DistillMergeHuman, groupingSourceDefault
}

// setThreshold takes a configured similarity_threshold from path, or
// warns and keeps the default when it is outside (0,1).
func (c *DistillGroupingConfig) setThreshold(path string, v float64) {
	if v > 0 && v < 1 {
		c.SimilarityThreshold, c.SimilarityThresholdSource = v, path
		return
	}
	c.Warnings = append(c.Warnings, fmt.Sprintf(
		"%s: distill.similarity_threshold %v is outside (0,1); using default %v",
		path, v, defaultSimilarityThreshold))
}

// setTieMargin takes a configured tie_margin from path, or warns and
// keeps the default when it is outside [0,0.5).
func (c *DistillGroupingConfig) setTieMargin(path string, v float64) {
	if v >= 0 && v < 0.5 {
		c.TieMargin, c.TieMarginSource = v, path
		return
	}
	c.Warnings = append(c.Warnings, fmt.Sprintf(
		"%s: distill.tie_margin %v is outside [0,0.5); using default %v",
		path, v, defaultTieMargin))
}

// setMinThemeSize takes a configured min_theme_size from path, or warns
// and keeps the default when it is not a whole number from 1 to
// maxMinThemeSize.
func (c *DistillGroupingConfig) setMinThemeSize(path string, v float64) {
	if v >= 1 && v <= maxMinThemeSize && v == math.Trunc(v) {
		c.MinThemeSize, c.MinThemeSizeSource = int(v), path
		return
	}
	c.Warnings = append(c.Warnings, fmt.Sprintf(
		"%s: distill.min_theme_size %v is not a whole number from 1 to %d; using default %v",
		path, v, maxMinThemeSize, defaultMinThemeSize))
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

// setMaxNewPerTheme takes a configured max_new_per_theme from path, or
// warns and keeps the default when it is not a whole number from 1 to
// maxMaxNewPerTheme.
func (c *DistillGroupingConfig) setMaxNewPerTheme(path string, v float64) {
	if v >= 1 && v <= maxMaxNewPerTheme && v == math.Trunc(v) {
		c.MaxNewPerTheme, c.MaxNewPerThemeSource = int(v), path
		return
	}
	c.Warnings = append(c.Warnings, fmt.Sprintf(
		"%s: distill.max_new_per_theme %v is not a whole number from 1 to %d; using default %v",
		path, v, maxMaxNewPerTheme, defaultMaxNewPerTheme))
}
