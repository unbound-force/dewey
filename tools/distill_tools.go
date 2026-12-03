package tools

// Distill automation MCP tools (018-weekly-distill-automation, T036):
// the unattended distill pipeline's three server-side stages — scope
// computation, theme grouping, and rolling per-theme PRs — exposed as
// the `scope`, `group_learners`, and `rolling_pr` MCP tools named by
// the distiller agent's frontmatter allowlist
// (contracts/distiller-allowlist.md Registration).
//
// The tools wrap the pipeline functions (tools/scope.go, tools/group.go,
// tools/rolling_pr.go) so the distiller agent — whose tool boundary
// denies direct file writes and arbitrary shell — drives the pipeline
// entirely through this surface: the agent supplies identities and
// grouping output, and every filesystem read, git operation, and PR
// mutation happens server-side behind the pipeline's own guards.
// GuardDistillTier rejects `tier: validated` at every write path the
// tools can reach, the no-op and run artifacts are recorded here where
// the vault is reachable (FR-021), and scope never consults a model or
// the question tool — ambiguity degrades deterministically (FR-006).
//
// Input structs live in this package rather than types/ because they
// carry tools.Theme and tools.ScopeSet values, and types/ cannot import
// tools (tools already imports types; the reverse would be circular).

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/unbound-force/dewey/v3/embed"
	"github.com/unbound-force/dewey/v3/gitref"
	"github.com/unbound-force/dewey/v3/llm"
	"github.com/unbound-force/dewey/v3/store"
)

// Distill implements the scope, group_learners, and rolling_pr MCP
// tools: the unattended distill pipeline's server-side stages. The
// store backs the scope computation's SQLite learning union (nil is
// tolerated — the filesystem leg remains authoritative for the
// file-backed learnings), the embedder backs theme grouping's
// embedding-cosine assignments (nil selects the documented tag-fallback
// degraded mode), and the vault path anchors every git, filesystem, and
// artifact operation.
type Distill struct {
	store     *store.Store
	embedder  embed.Embedder
	vaultPath string
	// gitRunner and ghRunner are optional injection seams forwarded to
	// the rolling-PR stage's RollingPROptions (nil selects the
	// production exec runners — the same default ManageRollingPRs
	// applies). NewDistill leaves both nil; in-package tests inject
	// scripted runners so the handler's happy path runs without git
	// remotes or gh binaries (CS-007 dependency injection).
	gitRunner gitref.Runner
	ghRunner  GhRunner
	// synth writes each rolling PR's article (#328); a real rolling_pr
	// run refuses without an available one. Nil is allowed at
	// construction: scope, grouping, and dry runs do not use it.
	synth llm.Synthesizer
}

// NewDistill creates the distill pipeline handler over the given store,
// embedder, and vault path. All three fields are optional at
// construction: a nil store degrades scope's filesystem fallback, a nil
// embedder degrades grouping to tag centroids, and an empty vault path
// fails every handler at call time with a clear error (the server
// always configures the vault; the guard documents the invariant).
func NewDistill(s *store.Store, e embed.Embedder, synth llm.Synthesizer, vaultPath string) *Distill {
	return &Distill{store: s, embedder: e, synth: synth, vaultPath: vaultPath}
}

// --- scope (contracts/scope.md) ---

// DistillScopeInput is the scope tool's input: the vault, default-branch
// ref, and exclusion policy are resolved server-side from the server's
// configuration — the tool takes nothing from the caller but the
// optional backlog window, so the same server state always yields the
// same scope (FR-005 determinism).
type DistillScopeInput struct {
	// BacklogFrom optionally bounds the scope to learnings created on or
	// before this UTC date (YYYY-MM-DD) — the --backlog-from backlog
	// bootstrap (FR-020). Empty means the current unbounded scope.
	// Legacy identities without an embedded timestamp always pass the
	// filter; an unparseable date fails closed with an error rather
	// than silently dropping the bound.
	BacklogFrom string `json:"backlog_from,omitempty"`
}

// distillScopeResult is the scope tool's result: the computed set, the
// FR-021 no-op signal, and the policy warnings the computation logged.
type distillScopeResult struct {
	// Scope is the deterministic scope set (sorted identities,
	// provenance).
	Scope ScopeSet `json:"scope"`
	// NoOp reports InScope == ∅: the run exits here — no PR, no
	// comment, one durable artifact recorded server-side.
	NoOp bool `json:"no_op"`
	// NoOpReason carries the artifact's no_op_reason on a no-op.
	NoOpReason string `json:"no_op_reason,omitempty"`
	// Artifact is the recorded no-op artifact's path (joined from the
	// vault root; no-op runs only).
	Artifact string `json:"artifact,omitempty"`
	// Warnings lists the distill-policy warnings (over-limit,
	// unparseable, unknown keys) the load surfaced.
	Warnings []string `json:"warnings,omitempty"`
	// RunID names the run state file recording this scope (non-empty
	// scopes only). Pass it to group_learners and then rolling_pr
	// instead of copying identities or themes between calls.
	RunID string `json:"run_id,omitempty"`
}

// Scope implements the `scope` MCP tool: compute the unattended distill
// scope — every learning identity at the vault's default-branch ref,
// minus the identities cited by compiled articles' frontmatter sources,
// minus distill-policy tag exclusions. Deterministic from git alone
// (FR-005), never interactive (FR-006), and a degraded filesystem
// fallback when the ref is unavailable. An empty scope exits no-op: the
// FR-021 artifact is recorded server-side (the agent cannot write
// files) and the result carries no_op with the artifact path so the
// caller knows to stop without opening or commenting on anything.
func (d *Distill) Scope(ctx context.Context, _ *mcp.CallToolRequest, input DistillScopeInput) (*mcp.CallToolResult, any, error) {
	if d.vaultPath == "" {
		return errorResult("scope: vault path is not configured"), nil, nil
	}
	if input.BacklogFrom != "" {
		// Fail closed on an unparseable date: a typo'd bound must
		// surface as an error, never as a silently unbounded scope
		// (which would distill the wrong learnings) or an empty one
		// (which would record a bogus no-op run).
		if _, err := time.Parse("2006-01-02", input.BacklogFrom); err != nil {
			return errorResult(fmt.Sprintf("scope: backlog_from must be YYYY-MM-DD, got %q: %v", input.BacklogFrom, err)), nil, nil
		}
	}
	scope, warnings, err := d.computeScope(ctx, input.BacklogFrom)
	if err != nil {
		return errorResult(err.Error()), nil, nil
	}
	result := distillScopeResult{Scope: scope, Warnings: warnings}
	if scope.Empty {
		// The no-op artifact is the sole audit surface for an empty
		// scope (FR-021): no PR or issue body exists on this path, so
		// the tool records it server-side rather than leaving the
		// audit to an agent that cannot write files.
		artifact, err := RecordNoOpDistillRun(d.vaultPath, scope)
		if err != nil {
			return errorResult(fmt.Sprintf("scope: record no-op artifact: %v", err)), nil, nil
		}
		result.NoOp = true
		result.NoOpReason = NoOpReasonEmptyScope
		result.Artifact = artifact
	} else {
		// A non-empty scope is recorded as a run the later stages
		// read by run_id, so the in-scope identities never have to
		// pass back through the agent.
		runID, err := d.recordScopeRun(ctx, scope, input.BacklogFrom)
		if err != nil {
			return errorResult(fmt.Sprintf("scope: record run: %v", err)), nil, nil
		}
		result.RunID = runID
	}
	res, err := jsonTextResult(result)
	if err != nil {
		return nil, nil, fmt.Errorf("scope: %w", err)
	}
	return res, nil, nil
}

// computeScope runs the deterministic scope computation with the
// optional backlog bound — the scope tool's core, shared with the
// staleness check that later stages run against a recorded run.
func (d *Distill) computeScope(ctx context.Context, backlogFrom string) (ScopeSet, []string, error) {
	// The policy file is vault-rooted, never CWD-rooted
	// (contracts/scope.md Policy Exclusions: repository root resolved
	// via the configured vault path; CWD never used). A missing file
	// means no exclusions — LoadDistillPolicy's documented default.
	policyPath := filepath.Join(d.vaultPath, ".uf", "dewey", "distill-policy.yaml")
	policy, warnings := LoadDistillPolicy(policyPath)
	scope, err := ComputeScope(ctx, d.vaultPath, StoreLearningPageNames(d.store), policy)
	if err != nil {
		return ScopeSet{}, nil, err
	}
	if backlogFrom != "" {
		// The window bound is the only caller input, and it is a
		// pure narrowing of the deterministic set: FilterScopeBy-
		// BacklogDate keeps sorted order and provenance, drops only
		// identities created after the cutoff date, and lets
		// legacy no-timestamp identities pass. The caller validated
		// the date.
		from, err := time.Parse("2006-01-02", backlogFrom)
		if err != nil {
			return ScopeSet{}, nil, fmt.Errorf("scope: backlog_from must be YYYY-MM-DD, got %q: %w", backlogFrom, err)
		}
		scope = FilterScopeByBacklogDate(scope, from)
	}
	return scope, warnings, nil
}

// recordScopeRun saves a new run state file for scope and returns its
// run_id.
func (d *Distill) recordScopeRun(ctx context.Context, scope ScopeSet, backlogFrom string) (string, error) {
	now := time.Now().UTC()
	runID, err := newRunID(now)
	if err != nil {
		return "", err
	}
	state := distillRunState{
		Schema:      distillRunStateSchema,
		RunID:       runID,
		CreatedAt:   now,
		VaultHead:   vaultHead(ctx, d.gitRunner, d.vaultPath),
		BacklogFrom: backlogFrom,
		Provenance:  scope.Provenance,
		ScopeDigest: scopeDigest(scope.InScope),
		InScope:     append([]string(nil), scope.InScope...),
	}
	if err := saveDistillRunState(d.vaultPath, state); err != nil {
		return "", err
	}
	pruneDistillRunStates(d.vaultPath, now)
	return runID, nil
}

// loadFreshRun loads runID's state and refuses it when stale.
func (d *Distill) loadFreshRun(ctx context.Context, runID string) (distillRunState, error) {
	state, err := loadDistillRunState(d.vaultPath, runID)
	if err != nil {
		return distillRunState{}, err
	}
	if err := d.checkRunFresh(ctx, state); err != nil {
		return distillRunState{}, err
	}
	return state, nil
}

// --- group_learners (contracts/grouping.md) ---

// DistillGroupInput is the group_learners tool's input. Pass RunID —
// the scope tool's run_id — and the tool reads the in-scope identities
// from the run and records its themes back to it. Learning texts,
// supersession edges, and existing compiled articles are re-derived
// server-side from the vault (CollectGroupInput) — the agent never
// carries file contents or identity lists.
type DistillGroupInput struct {
	// RunID is the scope tool's run_id.
	RunID string `json:"run_id,omitempty"`
	// InScope is the deprecated pre-run_id input: the identities to
	// group, copied from the scope result. Accepted for one release
	// alongside run_id (never together with it); the result then
	// carries the full themes as before.
	InScope []string `json:"in_scope,omitempty"`
}

// distillGroupResult is the group_learners tool's legacy (in_scope)
// result: the full themes and the grouping mode.
type distillGroupResult struct {
	// Themes is the grouping output — one rolling PR per theme, sorted
	// by name.
	Themes []Theme `json:"themes"`
	// EmbeddingsAvailable reports whether the embedding assignments ran
	// (false means the documented tag-centroid degraded mode; each
	// AssignmentDecision.Source records the mode per member).
	EmbeddingsAvailable bool `json:"embeddings_available"`
	// Grouping records the similarity threshold and tie margin this run
	// grouped with, and where each came from, so a run's decisions can
	// be traced to the calibration that produced them.
	Grouping DistillGroupingConfig `json:"grouping"`
	// Deferred lists the new themes held back below
	// distill.min_theme_size; they are not in Themes.
	Deferred []DeferredTheme `json:"deferred,omitempty"`
}

// distillGroupSummary is the group_learners tool's run_id result: a
// compact summary of the themes recorded in the run. Members and
// decisions stay in the run file; rolling_pr reads them from there.
type distillGroupSummary struct {
	// RunID echoes the run the themes were recorded to.
	RunID string `json:"run_id"`
	// ScopeSize is the number of in-scope identities grouped.
	ScopeSize int `json:"scope_size"`
	// Grouped is the number of identities the themes hold. Grouping
	// partitions the scope, so Grouped + DeferredMembers == ScopeSize.
	Grouped int `json:"grouped"`
	// DeferredThemes is the number of new themes held back below
	// distill.min_theme_size; they open no PR this run.
	DeferredThemes int `json:"deferred_themes,omitempty"`
	// DeferredMembers is the number of learnings in DeferredThemes; they
	// stay in scope for a later run.
	DeferredMembers int `json:"deferred_members,omitempty"`
	// MinThemeSize is the distill.min_theme_size this run grouped with.
	MinThemeSize int `json:"min_theme_size"`
	// EmbeddingsAvailable reports whether the embedding assignments ran.
	EmbeddingsAvailable bool `json:"embeddings_available"`
	// DecisionMix counts every theme's decisions by source.
	DecisionMix map[string]int `json:"decision_mix"`
	// Themes summarizes each theme, sorted by name.
	Themes []distillThemeSummary `json:"themes"`
}

// distillThemeSummary is one theme in distillGroupSummary.
type distillThemeSummary struct {
	// Name is the theme's name.
	Name string `json:"name"`
	// ExistingArticle is the compiled article the theme adds to, if any.
	ExistingArticle string `json:"existing_article,omitempty"`
	// Members is the theme's member count.
	Members int `json:"members"`
	// Supersessions is the theme's supersession link count.
	Supersessions int `json:"supersessions,omitempty"`
	// DecisionMix counts the theme's decisions by source.
	DecisionMix map[string]int `json:"decision_mix"`
}

// GroupLearners implements the `group_learners` MCP tool: merge the
// in-scope identities into must-colocate supersession components, then
// assign each to its closest compiled article by embedding cosine
// (tag-centroid fallback when embeddings are unavailable), with a
// deterministic tie-breaker — never a question (FR-006). Every
// assignment carries its source and confidence (FR-010).
//
// With run_id the identities come from the run file, a stale run is
// refused, the themes are recorded back to the run, and the result is
// a compact summary. The deprecated in_scope input keeps its old
// behavior for one release. An empty scope is a caller error either
// way: the scope tool exits no-op before grouping (and records no run),
// so reaching this tool with nothing to group means the pipeline was
// driven out of order.
func (d *Distill) GroupLearners(ctx context.Context, req *mcp.CallToolRequest, input DistillGroupInput) (*mcp.CallToolResult, any, error) {
	if d.vaultPath == "" {
		return errorResult("group_learners: vault path is not configured"), nil, nil
	}
	if input.RunID != "" && len(input.InScope) > 0 {
		return errorResult("group_learners: pass run_id or in_scope, not both — run_id is the supported input; in_scope is deprecated"), nil, nil
	}
	var state distillRunState
	inScope := input.InScope
	if input.RunID != "" {
		var err error
		state, err = d.loadFreshRun(ctx, input.RunID)
		if err != nil {
			return errorResult("group_learners: " + err.Error()), nil, nil
		}
		inScope = state.InScope
	}
	if len(inScope) == 0 {
		return errorResult("group_learners: run_id is required (in_scope is empty) — the scope tool exits no-op before grouping; an empty scope has no themes to group"), nil, nil
	}
	// CollectGroupInput re-derives texts, edges, and articles from the
	// vault at the resolved ref. Only the in-scope identities feed the
	// ScopeSet here — the grouping contract consumes nothing else from
	// the scope result.
	groupInput, err := CollectGroupInput(ctx, d.vaultPath, ScopeSet{InScope: sortedIdentities(setOf(inScope))})
	if err != nil {
		return errorResult(err.Error()), nil, nil
	}
	grouping := ReadDistillGroupingConfig(filepath.Join(d.vaultPath, deweyWorkspaceDir))
	opts := GroupOptions{Embedder: d.embedder}
	grouping.apply(&opts)
	// Embedding a large scope takes minutes; the heartbeat keeps a client
	// that resets its timeout on progress from cancelling the call.
	prog := newProgressReporter(ctx, req, fmt.Sprintf("group_learners: grouping %d learnings", len(inScope)))
	defer prog.close()
	grouped := GroupLearners(ctx, groupInput, opts)
	themes, deferred := DeferSmallThemes(grouped, grouping.MinThemeSize)
	if input.RunID == "" {
		payload := distillGroupResult{
			Themes:              themes,
			EmbeddingsAvailable: d.embedder != nil,
			Grouping:            grouping,
			Deferred:            deferred,
		}
		res, err := jsonTextResult(payload)
		if err != nil {
			return nil, nil, fmt.Errorf("group_learners: %w", err)
		}
		return res, nil, nil
	}
	state.Grouping = &distillRunGrouping{
		GroupedAt:           time.Now().UTC(),
		EmbeddingsAvailable: d.embedder != nil,
		Themes:              themes,
		Deferred:            deferred,
		MinThemeSize:        grouping.MinThemeSize,
	}
	if err := saveDistillRunState(d.vaultPath, state); err != nil {
		return errorResult(fmt.Sprintf("group_learners: record themes to run %s: %v", state.RunID, err)), nil, nil
	}
	res, err := jsonTextResult(summarizeGrouping(state))
	if err != nil {
		return nil, nil, fmt.Errorf("group_learners: %w", err)
	}
	return res, nil, nil
}

// summarizeGrouping builds the compact group_learners result for a run
// whose grouping is recorded.
func summarizeGrouping(state distillRunState) distillGroupSummary {
	summary := distillGroupSummary{
		RunID:               state.RunID,
		ScopeSize:           len(state.InScope),
		EmbeddingsAvailable: state.Grouping.EmbeddingsAvailable,
		DeferredThemes:      len(state.Grouping.Deferred),
		DeferredMembers:     deferredMemberCount(state.Grouping.Deferred),
		MinThemeSize:        state.Grouping.MinThemeSize,
		DecisionMix:         make(map[string]int),
		Themes:              make([]distillThemeSummary, 0, len(state.Grouping.Themes)),
	}
	for _, t := range state.Grouping.Themes {
		ts := distillThemeSummary{
			Name:            t.Name,
			ExistingArticle: t.ExistingArticle,
			Members:         len(t.Members),
			Supersessions:   len(t.Supersessions),
			DecisionMix:     make(map[string]int),
		}
		for _, dec := range t.Decisions {
			ts.DecisionMix[dec.Source]++
			summary.DecisionMix[dec.Source]++
		}
		summary.Grouped += len(t.Members)
		summary.Themes = append(summary.Themes, ts)
	}
	sort.Slice(summary.Themes, func(i, j int) bool { return summary.Themes[i].Name < summary.Themes[j].Name })
	return summary
}

// --- rolling_pr (contracts/rolling-pr.md) ---

// DistillRollingPRInput is the rolling_pr tool's input. Pass RunID —
// the run group_learners recorded its themes to — plus the optional
// lint findings and dry_run flag. The in-scope identities come from the
// themes' members — grouping partitions the scope, so the union of
// members is exactly the scope — and the learning texts are re-derived
// server-side from the vault, keeping the agent's payload free of
// identity lists and file contents.
type DistillRollingPRInput struct {
	// RunID is the scope tool's run_id, after group_learners recorded
	// its themes to it.
	RunID string `json:"run_id,omitempty"`
	// Themes is the deprecated pre-run_id input: the group_learners
	// output copied into the call. Accepted for one release alongside
	// run_id (never together with it).
	Themes []Theme `json:"themes,omitempty"`
	// Lint optionally maps theme name → lint finding lines for the
	// review queue body (#147 anchor_drift / embedding_gap).
	Lint map[string][]string `json:"lint,omitempty"`
	// DryRun selects the output-only preview (the /dewey-distill-auto
	// --dry-run flag): the tool runs the same preconditions and open-PR
	// resolution as a real run but mutates nothing and records no run
	// artifact — each theme reports would_create or would_update.
	DryRun bool `json:"dry_run,omitempty"`
}

// distillRollingPRResult is the rolling_pr tool's result: the per-theme
// outcomes and the durable run artifact's path.
type distillRollingPRResult struct {
	// Results reports one outcome per theme: branch, PR number, state,
	// labels, head SHA, human-commit preservation, and the guards the
	// run enforced.
	Results []RollingPRResult `json:"results"`
	// Artifact is the recorded run artifact's path (joined from the
	// vault root; FR-021 audit surface).
	Artifact string `json:"artifact"`
	// NoOpReason is set when the run opened no PR because every theme
	// was deferred below distill.min_theme_size.
	NoOpReason string `json:"no_op_reason,omitempty"`
	// DeferredThemes counts the new themes the run held back below
	// distill.min_theme_size.
	DeferredThemes int `json:"deferred_themes,omitempty"`
}

// RollingPR implements the `rolling_pr` MCP tool: create or update one
// rolling dewey-distill/<theme> PR per theme — fresh branch, draft
// articles, and human-gate PR for new themes; rebase-preserving-human-
// commits updates with review-queue bodies and force-with-lease pushes
// for existing ones. Never writes `tier: validated` (GuardDistillTier
// rejects it at the render path), never overwrites a human edit
// (regeneration guard), and records the durable run artifact server-side
// (the agent cannot write files). Git and gh runners default to the
// production exec runners; the base pins the vault's HEAD at run start.
//
// A real run writes its artifact before the first theme and rewrites it
// after each theme, so a run that is cancelled (an MCP timeout) or
// fails part-way still records the themes it finished, with status
// incomplete.
func (d *Distill) RollingPR(ctx context.Context, req *mcp.CallToolRequest, input DistillRollingPRInput) (*mcp.CallToolResult, any, error) {
	if d.vaultPath == "" {
		return errorResult("rolling_pr: vault path is not configured"), nil, nil
	}
	if input.RunID != "" && len(input.Themes) > 0 {
		return errorResult("rolling_pr: pass run_id or themes, not both — run_id is the supported input; themes is deprecated"), nil, nil
	}
	// Rolling PRs carry synthesized articles (#328): a real run needs an
	// available synthesizer and refuses up front, before recording a run
	// or touching a branch. A dry run previews without one.
	if res := rollingSynthGuard(input.DryRun, d.synth); res != nil {
		return res, nil, nil
	}
	themes, deferred, res := d.resolveRollingThemes(ctx, input.RunID, input.Themes)
	if res != nil {
		return res, nil, nil
	}
	if len(themes) == 0 {
		return d.emptyThemesResult(input, deferred)
	}
	// Grouping partitions the scope, so the themes' members are exactly
	// the in-scope identities. Texts are re-derived at the resolved ref
	// — the same source scope and grouping read — rather than carried
	// through the agent payload (the working tree is clean on every
	// path that reaches here, so ref and working tree agree).
	identities := themeMemberIdentities(themes)
	groupInput, err := CollectGroupInput(ctx, d.vaultPath, ScopeSet{InScope: identities})
	if err != nil {
		return errorResult(err.Error()), nil, nil
	}
	// One PR per theme takes tens of seconds, so a large run outlasts a
	// client's request timeout; progress after each theme (and the
	// heartbeat between) keeps a client that resets its timeout on
	// progress from cancelling the call partway.
	prog := newProgressReporter(ctx, req, fmt.Sprintf("rolling_pr: %d themes", len(themes)))
	defer prog.close()
	// The run options default to the production runners; injected
	// seams (tests) forward through unchanged.
	cfg := ReadDistillGroupingConfig(filepath.Join(d.vaultPath, deweyWorkspaceDir))
	opts := RollingPROptions{
		VaultDir:       d.vaultPath,
		GitRunner:      d.gitRunner,
		GhRunner:       d.ghRunner,
		Synthesizer:    d.synth,
		MaxNewPerTheme: cfg.MaxNewPerTheme,
		Merge:          cfg.Merge,
		AuditSample:    cfg.AuditSample,
	}
	prInput := RollingPRInput{
		Themes: themes,
		Texts:  groupInput.Texts,
		Lint:   input.Lint,
		DryRun: input.DryRun,
	}
	// A dry run records no artifact: the preview result is the run's
	// entire output (contracts/rolling-pr.md), and a preview must not
	// append to the audit history that describes real runs.
	if input.DryRun {
		results, err := ManageRollingPRs(ctx, opts, prInput)
		if err != nil {
			return errorResult(err.Error()), nil, nil
		}
		return rollingPRResult(results, "", len(deferred))
	}
	// The run artifact is the audit surface for what the run touched
	// (FR-021): every theme grouped, every PR created or updated, and
	// the scope size the themes partition. It is written before the
	// first theme and rewritten after each one, so a cancelled call
	// still leaves the themes it finished on record. Because it is
	// written first, a run that ManageRollingPRs refuses before any
	// theme (a dirty tracked tree, a failed gh pr list, an invalid
	// branch) is also on record: status incomplete, no completed
	// themes, and the refusal as its error.
	rec := newDistillRunRecorder(d.vaultPath, input.RunID, themes, deferred)
	rec.record.Merge = cfg.Merge
	artifact, err := rec.start()
	if err != nil {
		return errorResult(fmt.Sprintf("rolling_pr: record run artifact: %v", err)), nil, nil
	}
	finished := 0
	prInput.OnThemeDone = func(r RollingPRResult) {
		rec.themeDone(r)
		finished++
		prog.step(fmt.Sprintf("rolling_pr: %d/%d themes done (%s: %s)", finished, len(themes), r.Theme, r.State))
	}
	results, runErr := ManageRollingPRs(ctx, opts, prInput)
	if err := rec.finish(runErr); err != nil {
		return errorResult(fmt.Sprintf("rolling_pr: record run artifact %s: %v", artifact, err)), nil, nil
	}
	if runErr != nil {
		return errorResult(fmt.Sprintf("%v (run artifact %s records the %d theme(s) finished before the failure)", runErr, artifact, rec.completed())), nil, nil
	}
	return rollingPRResult(results, artifact, len(deferred))
}

// rollingSynthGuard refuses a real rolling_pr run that has no available
// synthesizer (#328): rolling PRs carry synthesized articles, so a run
// without one could only produce the raw-append PRs the design removed.
// A dry run previews without one. A nil result means the run may proceed.
func rollingSynthGuard(dryRun bool, synth llm.Synthesizer) *mcp.CallToolResult {
	if dryRun {
		return nil
	}
	if synth != nil && synth.Available() {
		return nil
	}
	return errorResult("rolling_pr: " + synthesisUnavailableReason(synth) +
		"; rolling PRs carry synthesized articles, so configure synthesis in config.yaml (see dewey doctor) and run again")
}

// resolveRollingThemes resolves the themes a rolling_pr run manages: the
// server-side run state when run_id is set (the supported input), or the
// deprecated inline themes otherwise. A non-nil result is a refusal —
// the run could not be loaded, or its grouping holds no themes yet.
func (d *Distill) resolveRollingThemes(ctx context.Context, runID string, themes []Theme) ([]Theme, []DeferredTheme, *mcp.CallToolResult) {
	if runID == "" {
		return themes, nil, nil
	}
	state, err := d.loadFreshRun(ctx, runID)
	if err != nil {
		return nil, nil, errorResult("rolling_pr: " + err.Error())
	}
	if state.Grouping == nil {
		return nil, nil, errorResult(fmt.Sprintf("rolling_pr: run %s has no themes yet — call group_learners with this run_id first", state.RunID))
	}
	return state.Grouping.Themes, state.Grouping.Deferred, nil
}

// emptyThemesResult ends a rolling_pr call whose grouping holds no
// themes: when the run deferred new themes below distill.min_theme_size
// it reports the recorded no-op, and otherwise an empty grouping is an
// error — there is nothing to roll.
func (d *Distill) emptyThemesResult(input DistillRollingPRInput, deferred []DeferredTheme) (*mcp.CallToolResult, any, error) {
	if len(deferred) > 0 {
		return d.deferredNoOp(input, deferred)
	}
	return errorResult("rolling_pr: no themes — pass the run_id group_learners recorded its themes to; an empty grouping has no PRs to roll"), nil, nil
}

// deferredNoOp ends a rolling_pr run whose every theme was deferred
// below distill.min_theme_size: no PR to open, so a real run records the
// FR-021 no-op artifact and a dry run records nothing.
func (d *Distill) deferredNoOp(input DistillRollingPRInput, deferred []DeferredTheme) (*mcp.CallToolResult, any, error) {
	artifact := ""
	if !input.DryRun {
		var err error
		artifact, err = RecordDeferredDistillRun(d.vaultPath, input.RunID, deferred)
		if err != nil {
			return errorResult(fmt.Sprintf("rolling_pr: record no-op artifact: %v", err)), nil, nil
		}
	}
	res, err := jsonTextResult(distillRollingPRResult{
		Results:        []RollingPRResult{},
		Artifact:       artifact,
		NoOpReason:     NoOpReasonAllThemesDeferred,
		DeferredThemes: len(deferred),
	})
	if err != nil {
		return nil, nil, fmt.Errorf("rolling_pr: %w", err)
	}
	return res, nil, nil
}

// rollingPRResult renders the rolling_pr tool result.
func rollingPRResult(results []RollingPRResult, artifact string, deferred int) (*mcp.CallToolResult, any, error) {
	res, err := jsonTextResult(distillRollingPRResult{Results: results, Artifact: artifact, DeferredThemes: deferred})
	if err != nil {
		return nil, nil, fmt.Errorf("rolling_pr: %w", err)
	}
	return res, nil, nil
}

// themeMemberIdentities returns the sorted union of the themes'
// members — the in-scope set the grouping partitioned.
func themeMemberIdentities(themes []Theme) []string {
	members := make(map[string]struct{})
	for _, t := range themes {
		for _, id := range t.Members {
			members[id] = struct{}{}
		}
	}
	return sortedIdentities(members)
}

// distillRunRecorder keeps one real rolling_pr run's FR-021 artifact
// current: written with status running before the first theme,
// rewritten after each finished theme, and closed as complete or
// incomplete. The artifact therefore survives a cancelled call with the
// themes the run finished.
type distillRunRecorder struct {
	vaultDir string
	path     string
	record   DistillRunRecord
	// writeErr is the first per-theme rewrite failure; finish reports
	// it if the final rewrite cannot repair the file.
	writeErr error
}

// newDistillRunRecorder builds the recorder's initial record: theme
// names sorted, the deferred themes' names, and the scope size the
// themes and deferred themes together partition.
func newDistillRunRecorder(vaultDir, runID string, themes []Theme, deferred []DeferredTheme) *distillRunRecorder {
	themeNames := make([]string, 0, len(themes))
	scopeSize := deferredMemberCount(deferred)
	for _, t := range themes {
		themeNames = append(themeNames, t.Name)
		scopeSize += len(t.Members)
	}
	sort.Strings(themeNames)
	return &distillRunRecorder{
		vaultDir: vaultDir,
		record: DistillRunRecord{
			Schema:          distillRunRecordSchema,
			RunAt:           time.Now().UTC(),
			RunID:           runID,
			Status:          DistillRunRunning,
			ScopeSize:       scopeSize,
			Themes:          themeNames,
			ThemesCompleted: []string{},
			PRsTouched:      []string{},
			DeferredThemes:  deferredThemeNames(deferred),
		},
	}
}

// start writes the initial artifact and returns its path.
func (r *distillRunRecorder) start() (string, error) {
	path, err := WriteDistillRunArtifact(r.vaultDir, r.record)
	if err != nil {
		return "", err
	}
	r.path = path
	return path, nil
}

// themeDone records one finished theme — touched branches (created or
// updated states only; conflict and untouched themes pushed nothing)
// and the completed theme list, both sorted — and rewrites the
// artifact.
func (r *distillRunRecorder) themeDone(result RollingPRResult) {
	r.record.ThemesCompleted = append(r.record.ThemesCompleted, result.Theme)
	sort.Strings(r.record.ThemesCompleted)
	if result.State == RollingPRCreated || result.State == RollingPRUpdated {
		r.record.PRsTouched = append(r.record.PRsTouched, result.Branch)
		sort.Strings(r.record.PRsTouched)
	}
	if result.Audit != nil {
		if r.record.Audits == nil {
			r.record.Audits = make(map[string]*CitationAudit)
		}
		r.record.Audits[result.Theme] = result.Audit
	}
	if err := RewriteDistillRunArtifact(r.path, r.record); err != nil && r.writeErr == nil {
		r.writeErr = err
	}
}

// finish closes the artifact: complete when runErr is nil, otherwise
// incomplete with the error.
func (r *distillRunRecorder) finish(runErr error) error {
	r.record.Status = DistillRunComplete
	if runErr != nil {
		r.record.Status = DistillRunIncomplete
		r.record.Error = runErr.Error()
	}
	if err := RewriteDistillRunArtifact(r.path, r.record); err != nil {
		if r.writeErr != nil {
			return fmt.Errorf("%w (earlier: %v)", err, r.writeErr)
		}
		return err
	}
	return nil
}

// completed returns the number of themes finished so far.
func (r *distillRunRecorder) completed() int {
	return len(r.record.ThemesCompleted)
}

// setOf converts a slice into its set form.
func setOf(ids []string) map[string]struct{} {
	set := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		set[id] = struct{}{}
	}
	return set
}
