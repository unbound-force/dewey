# AGENTS.md

## Project Overview

Dewey is a knowledge graph MCP server that gives AI agents full access to Markdown knowledge bases. It supports **Logseq** and **Obsidian** with full read-write support — 55 MCP tools across navigate, search, analyze, write, decision, journal, flashcard, whiteboard, semantic search, compile, lint, promote, indexing, learning (storage and confirmed supersession), curate, verification, and distill automation categories. Hard fork of [graphthulhu](https://github.com/skridlevsky/graphthulhu), extended with persistent SQLite storage, vector-based semantic search via Ollama, pluggable content sources (disk, GitHub, web crawl, code), knowledge compilation with temporal intelligence, curated knowledge stores, pluggable LLM providers (Ollama, Vertex AI, any OpenAI-compatible gateway), and trust tiers.

- **Language**: Go 1.25+
- **Module**: `github.com/unbound-force/dewey/v3`
- **License**: MIT (original graphthulhu) + Unbound Force copyright

## Core Mission

- **Strategic Architecture**: Engineers shift from manual coding to directing an "infinite supply of junior developers" (AI agents).
- **Outcome Orientation**: Focus on conveying business value and user intent rather than low-level technical sub-tasks.
- **Intent-to-Context**: Treat specs and rules as the medium through which human intent is manifested into code.

## Behavioral Constraints

- **Zero-Waste Mandate**: No orphaned code, unused dependencies, or "Feature Zombie" bloat.
- **Neighborhood Rule**: Changes must be audited for negative impacts on adjacent modules or the wider ecosystem. The 37 inherited graphthulhu MCP tools must continue to work identically after any change.
- **Intent Drift Detection**: Evaluation must detect when the implementation drifts away from the original human-written "Statement of Intent."
- **Automated Governance**: Primary feedback is provided via automated constraints (CI, Gaze quality gates, constitution checks), reserving human energy for high-level security and logic.

### Gatekeeping Value Protection

Agents MUST NOT modify values that serve as quality or
governance gates to make an implementation pass. The
following categories are protected:

1. **Coverage thresholds and CRAP scores** — minimum
   coverage percentages, CRAP score limits, coverage
   ratchets
2. **Severity definitions and auto-fix policies** —
   CRITICAL/HIGH/MEDIUM/LOW boundaries, auto-fix
   eligibility rules
3. **Convention pack rule classifications** —
   MUST/SHOULD/MAY designations on convention pack rules
   (downgrading MUST to SHOULD is prohibited)
4. **CI flags and linter configuration** — `-race`,
   `-count=1`, `govulncheck`, `golangci-lint` rules,
   pinned action SHAs
5. **Agent temperature and tool-access settings** —
   frontmatter `temperature`, `tools.write`, `tools.edit`,
   `tools.bash` restrictions
6. **Constitution MUST rules** — any MUST rule in
   `.specify/memory/constitution.md` or hero constitutions
7. **Review iteration limits and worker concurrency** —
   max review iterations, max concurrent Swarm workers,
   retry limits
8. **Workflow gate markers** — `<!-- spec-review: passed
   -->`, task completion checkboxes used as gates, phase
   checkpoint requirements

**What to do instead**: When an implementation cannot
meet a gate, the agent MUST stop, report which gate is
blocking and why, and let the human decide whether to
adjust the gate or rework the implementation. Modifying
a gate without explicit human authorization is a
constitution violation (CRITICAL severity).

### Workflow Phase Boundaries

Agents MUST NOT cross workflow phase boundaries:

- **Specify/Clarify/Plan/Tasks/Analyze/Checklist** phases:
  spec artifacts ONLY (`specs/NNN-*/` directory). No
  source code, test, agent, command, or config changes.
- **Implement** phase: source code changes allowed,
  guided by spec artifacts (Speckit, OpenSpec) or
  the change description (Quick).
- **Review** phase: findings and minor fixes only. No new
  features.

A phase boundary violation is treated as a process error.
The agent MUST stop and report the violation rather than
proceeding with out-of-phase changes.

## Technical Guardrails

- **CI Parity Gate**: Before marking any implementation task complete or declaring a PR ready, agents MUST replicate the CI checks locally. Read `.github/workflows/` to identify the exact commands CI runs, then execute those same commands. Any failure is a blocking error — a task is not complete until all CI-equivalent checks pass locally. Do not rely on a memorized list of commands; always derive them from the workflow files, which are the source of truth.
- **No CGO**: All dependencies MUST be pure Go. The constitution prohibits CGO unless no pure-Go alternative exists.
- **Local-Only Processing**: No data leaves the developer's machine by default. Embedding generation uses Ollama locally. Cloud providers (Vertex AI) and OpenAI-compatible gateways (OpenRouter, ENMaas, LiteLLM, vLLM, self-hosted) are opt-in via `config.yaml`; gateway credentials are environment-only.
- **Backward Compatibility**: All 37 inherited graphthulhu MCP tools MUST produce identical results after any change.
- **Index Format Bump**: Any PR that changes what indexing stores MUST bump the `IndexFormat` constant in `main.go`, so `dewey status` flags older indexes for reindex — the constant is the contract behind the `reindexRecommended` report.

## Council Governance Protocol

- **The Architect**: Must verify that "Intent Driving Implementation" is maintained.
- **The Adversary**: Acts as the primary "Automated Governance" gate for security.
- **The Guard**: Detects "Intent Drift" to ensure the business value remains intact.
- **The Tester**: Must verify that test quality, coverage strategy, and testability are maintained.
- **The Operator**: Audits deployment and operational readiness.

**Rule**: A Pull Request is only "Ready for Human" once the `/uf.review-council` command returns an **APPROVE** status from all reviewers.

### Review Council as PR Prerequisite

Before submitting a pull request, agents **must** run `/uf.review-council` and resolve all REQUEST CHANGES findings until all reviewers return APPROVE. There must be **minimal to no code changes** between the council's APPROVE verdict and the PR submission — the council reviews the final code, not a draft that changes afterward.

Workflow:
1. Complete all implementation tasks
2. Run CI checks locally (build, lint, vet, test)
3. Run `/uf.review-council` — fix any findings, re-run until APPROVE
4. Commit, push, and submit PR immediately after council APPROVE
5. Do NOT make further code changes between APPROVE and PR submission

Exempt from council review:
- Constitution amendments (governance documents, not code)
- Documentation-only changes (README, AGENTS.md, spec artifacts)
- Emergency hotfixes (must be retroactively reviewed)

## Workflow Tiers

Every change follows a workflow, but **which** workflow is decided per change — no single tier is mandatory. Pick the tier that fits the change's scope and risk. `/uf.unleash` does this automatically through the `tier-routing` skill when a change starts on `main` or an unrecognized branch (a tier-named branch missing its artifacts stops instead); agents working by hand apply the same rubric. The constitution (`.specify/memory/constitution.md`) remains the highest-authority document in this project — all work must align with it, whatever the tier.

| Tier | Choose when | Artifacts | Branch |
|------|-------------|-----------|--------|
| **Speckit** (strategic) | New capability or cross-cutting change: 3+ user stories, multiple subsystems, cross-repo impact | `specs/NNN-name/` (specify → clarify → plan → tasks → implement) | `NNN-<name>` |
| **OpenSpec** (tactical) | Focused feature or non-trivial fix: 1–2 user stories, bounded blast radius, one subsystem or interface | `openspec/changes/name/` (proposal → design → specs → tasks) via `/opsx-propose` and `/opsx-apply` | `opsx/<name>` |
| **Quick** | Trivial fix, chore, dependency bump, or docs change where ceremony exceeds value | None — acceptance is CI green plus code review | `quick/<name>` |

**Scope signals**: wording ("add a capability", "new subsystem", "migrate" point heavier; "fix typo", "bump version", "update docs" point to Quick), how many files and subsystems the change reaches, and how many user stories it implies. When signals conflict between two adjacent tiers, choose the heavier one: under-routing a large change loses gates, while over-routing a small one only adds ceremony.

**Risk floors** (escalate only): a change that touches security-sensitive code (secrets, tokens, crypto, permissions), authentication or authorization flows, data-loss paths (migrations, deletions, destructive operations), or breaks a public API contract **must** use OpenSpec at minimum — never Quick — or Speckit when scope warrants.

**Quality gates apply to every tier.** Quick skips spec artifacts, not review: CI must pass and the change still needs an approving code review before merge, with council review (`/uf.review-council`) per the exemptions above. Constitution amendments follow the constitution's own Governance section.

### Pipeline

The workflow is a strict, sequential pipeline. Each stage has a corresponding `/speckit.*` command:

```text
constitution → specify → clarify → plan → tasks → analyze → checklist → implement
```

| Command | Purpose |
|---------|---------|
| `/speckit.constitution` | Create or update the project constitution |
| `/speckit.specify` | Create a feature specification from a description |
| `/speckit.clarify` | Reduce ambiguity in the spec before planning |
| `/speckit.plan` | Generate the technical implementation plan |
| `/speckit.tasks` | Generate actionable, dependency-ordered task list |
| `/speckit.analyze` | Non-destructive cross-artifact consistency analysis |
| `/speckit.checklist` | Generate requirement quality validation checklists |
| `/speckit.implement` | Execute the implementation plan task by task |

### Ordering Constraints

1. Constitution must exist before specs.
2. Spec must exist before plan.
3. Plan must exist before tasks.
4. Tasks must exist before implementation and analysis.
5. Clarify should run before plan (skipping increases rework risk).
6. Analyze should run after tasks but before implementation.
7. All checklists must pass before implementation (or user must explicitly override).

### Strategic vs Tactical

| Criterion | Speckit (Strategic) | OpenSpec (Tactical) |
|-----------|:------------------:|:-------------------:|
| User stories | >= 3 | < 3 |
| Cross-repo impact | Yes | No |
| New MCP tools | Always | Never |
| Bug fix | Never | Always |
| Single-package maintenance | Never | Usually |

Trivial fixes, chores, and docs changes can take the Quick tier (`quick/<name>`, no spec artifacts) unless a risk floor applies. When signals conflict between adjacent tiers, choose the heavier one; if an OpenSpec change grows beyond 3 stories, escalate to Speckit.

### Branch Conventions

All three tiers enforce branch-based workflows:

- **Speckit** branches: `NNN-<short-name>`
  (e.g., `013-binary-rename`). Created automatically by
  `/speckit.specify`. Validated by `check-prerequisites.sh`
  at every pipeline step (hard gate).
- **OpenSpec** branches: `opsx/<change-name>`
  (e.g., `opsx/doctor-ux-improvement`). Created by
  `/opsx-propose`. Validated by `/opsx-apply` before
  implementation (hard gate).
- **Quick** branches: `quick/<change-name>`
  (e.g., `quick/fix-retry-flake`). Created by `/uf.unleash`
  tier routing. No spec artifacts; CI and code review
  still gate merge.

The `opsx/` prefix namespace ensures OpenSpec branches
are visually distinct from Speckit branches in
`git branch` output and do not collide with the
`NNN-*` numbering pattern.

### Task Completion Bookkeeping

When a task from `tasks.md` is completed during implementation, its checkbox **must** be updated from `- [ ]` to `- [x]` immediately. Do not defer this — mark tasks complete as they are finished, not in a batch after all work is done.

### Documentation Validation Gate

Before marking any task complete, you **must** validate whether the change requires documentation updates. Check and update as needed:

- `README.md` — new/changed commands, flags, output formats, or architecture
- `AGENTS.md` — new conventions, packages, patterns, or workflow changes
- GoDoc comments — new or modified exported functions, types, and packages
- Spec artifacts under `specs/` — if the change affects planned behavior

A task is not complete until its documentation impact has been assessed and any necessary updates have been made.

### Website Documentation Sync

When a change adds, modifies, or removes user-facing behavior (new commands, flags, output formats, MCP tools, configuration fields, or installation steps), a GitHub issue **must** be created in the `unbound-force/website` repository documenting what changed and what website pages need updating. This ensures the public documentation stays in sync with the codebase.

The issue should include:
- Which dewey feature/command changed
- Which website pages are affected (reference `content/docs/` paths when known)
- What specifically needs updating (new section, changed example, removed content)

Use `gh issue create --repo unbound-force/website --label docs` to create the issue. The issue title should follow the format: `docs: sync dewey <feature> documentation`. The `docs` label keeps sync issues consistent with their siblings (e.g., website#41, #113, #335).

Exempt from this requirement:
- Internal refactors with no user-facing changes
- Test-only changes
- Spec artifact updates (these live in the dewey repo, not the website)

### Commit Scope (Learnings)

Learnings written to `.uf/dewey/learnings/` (by `store_learning`, review-dispatch
proposal storage, or `dewey compile` runs) are non-rebuildable knowledge
artifacts, so they stay tracked on `main`: gitignoring them would risk silent
data loss when `graph.db` is deleted without a backup remote (dewey-publish
design). They MUST NOT be committed on a feature or PR branch:

- Leave new learnings untracked on feature branches. They reach `main`
  through a separate `chore/dewey-learnings-*` PR, which automation may open
  once a day per checkout (open one by hand without it). `uf_finale_stage` and
  `/uf.address-feedback` never stage them.
- Compiled articles (`.uf/dewey/compiled/*.md`) produced during a change
  still ride the feature PR.
- Keep `.uf/dewey/learnings/` OUT of `.gitignore`.
- Before committing learnings, screen them for credentials/secrets (the
  gitleaks MegaLinter job scans `.uf/` as a backstop, but do not rely on it
  alone).
- Prefer `dewey artifacts plan` to review what would be published, and use
  `dewey artifacts sync` when publishing stranded artifacts deliberately —
  it adds credential screening and audit trailers behind a human gate.
- Never force publication through the staging sweep: if a learning is not
  ready to be public, leave it uncommitted.

### Human-Gate Enforcement (Code Owners)

The `human-gate` GitHub label marks a PR as hands-off for tooling: agents and
bots must not approve, merge, or force it through. The label is an instruction
to tooling; CODEOWNERS is what actually enforces the gate. `.github/CODEOWNERS`
owns `.uf/dewey/compiled/**` and `.uf/dewey/knowledge/**`, so a PR touching
those paths stays blocked when a bot (e.g. `uf-divisor`) is the only approver
and becomes mergeable only once the code owner approves. This matters because
the default-branch ruleset requires a single approving review that a bot can
already satisfy and auto-merge is enabled — without the code-owner
requirement a bot approval could merge knowledge no human reviewed. Under
dewey #203 the merged, code-owner-approved PR is the trust vouch that makes a
page `validated`. Learnings-only `chore(dewey)` PRs remain auto-mergeable
because `.uf/dewey/learnings/**` is deliberately unowned; learnings are always
draft tier.

Enabling "Require review from Code Owners" in the default-branch ruleset
(ruleset 26764121 in unbound-force/dewey, and the corresponding ruleset in
unbound-force/unbound-force) is a repository-settings edit only an admin can
make. It is not code and is not committed here.

### Spec Commit Gate

All spec artifacts (`spec.md`, `plan.md`, `tasks.md`, and any other files under `specs/`) **must** be committed and pushed before implementation begins. Run `/speckit.implement` only after the spec commit is on the remote.

### Constitution Check

A mandatory gate at the planning phase. The constitution's four core principles — Composability First, Autonomous Collaboration, Observable Quality, and Testability — must each receive a PASS before proceeding. Constitution violations are automatically CRITICAL severity and non-negotiable.

## Core Principles

These principles (from the project constitution) guide all development:

1. **Composability First**: Dewey MUST be independently installable and usable without any other Unbound Force tool. Graceful degradation when Dewey tools are unavailable.
2. **Autonomous Collaboration**: All communication via MCP tool calls. No runtime coupling, shared memory, or direct function calls.
3. **Observable Quality**: Every result includes provenance metadata. Index state is auditable via `health` tool and `dewey status`.
4. **Testability**: Every package testable in isolation. Coverage ratchets enforced by CI. Missing coverage strategy is CRITICAL.

## Build & Test Commands

```bash
# Build
go build ./...

# Run all tests
go test -race -count=1 ./...

# Run tests with coverage (for Gaze)
go test -race -count=1 -coverprofile=coverage.out ./...

# Static analysis
go vet ./...

# Gaze quality report (local)
gaze crap --format=json --coverprofile=coverage.out --max-crapload=48 --max-gaze-crapload=45 ./...
```

Always run tests with `-race -count=1`. CI enforces this.

### Global CLI Flags

| Flag | Short | Description |
|------|-------|-------------|
| `--verbose` | `-v` | Enable debug logging (UUID seeds, block insertions, lock detection) |
| `--log-file PATH` | | Write logs to file in addition to stderr |
| `--no-embeddings` | | Skip embedding generation (on serve, index, reindex) |
| `--vault PATH` | | Path to vault (on serve, index, reindex, status, search, doctor, manifest, artifacts plan, artifacts sync) |

### CLI Commands

| Command | Description |
|---------|-------------|
| `dewey serve` | Start the MCP server (default when no subcommand) |
| `dewey init` | Initialize `.uf/dewey/` directory with config and sources; when `.opencode/` exists, also scaffolds `.opencode/agents/{curator,distiller}.md` and the `dewey-*` slash commands — tool-owned scaffolds carrying a final-line `dewey:scaffold` marker, refreshed on re-init when untouched and preserved when customized; user-owned config stays write-once |
| `dewey index` | Build or update the knowledge graph index from configured sources |
| `dewey reindex` | Delete and rebuild the index from scratch, including learnings and knowledge-store pages from their files |
| `dewey status` | Show index status (page/block/link counts, source info, trust-tier derivation state, which Dewey built the index and whether a reindex is recommended) |
| `dewey search` | Full-text search across the knowledge graph |
| `dewey source` | Manage content sources (add, list, remove) |
| `dewey doctor` | Run diagnostic checks on the index and environment |
| `dewey manifest` | Generate `.uf/dewey/manifest.md` — a structured summary of CLI commands, MCP tools, and exported packages discovered via AST parsing of Go source files |
| `dewey journal` | Append a block to a Logseq journal page |
| `dewey add` | Append a block to a named Logseq page |
| `dewey compile` | Synthesize stored learnings into compiled knowledge articles |
| `dewey lint` | Scan the knowledge base for quality issues (stale decisions, embedding gaps, contradictions, `citation_coverage` on store-backed compiled articles, knowledge store quality, `anchor_drift`/`anchor_missing` on `as_of`-pinned learnings; `--fix` marks drifted learnings `stale-unverified`) |
| `dewey promote` | Promote a draft compiled article or curated knowledge page by writing `tier: validated` into the page file's frontmatter on the current branch — the file diff, carried by a PR, is the promotion artifact; the DB tier is a cache recomputed on the next index. Only `compiled/` and `knowledge/` files are promotable (learnings stay draft forever); names resolve exact, then case-insensitive, then bare tags, then source doc IDs; ambiguous matches are refused; batch is all-or-nothing |
| `dewey curate` | Run the curation pipeline to extract structured knowledge from indexed sources into knowledge stores |
| `dewey artifacts` | Plan and publish stranded knowledge artifacts to git behind a human gate |
| `dewey gate` | Deterministic startup gates (`dewey gate auto-answer` refuses when the curator agent is configured for automatic question answering) |

### Content Source Types

| Type | Description | Required Config |
|------|-------------|-----------------|
| `disk` | Local markdown files | `path` |
| `github` | GitHub issues, PRs, discussions | `org`, `repos` |
| `web` | Web page crawling | `urls` |
| `code` | Source code indexing via language-aware AST chunking | `path`, `languages` |

The `code` source type uses the `chunker/` package to parse source files and extract high-signal blocks (exported functions, types, constants, Cobra commands, MCP tool registrations). Each source file produces one Document with markdown-formatted declarations. Test files (e.g., `*_test.go`) are automatically excluded.

## Architecture

MCP server + CLI tool with flat package layout:

```text
main.go              # Entry point, Cobra root command, serve logic
cli.go               # CLI subcommands (journal, add, search, init, index, reindex, status, source, doctor, manifest, compile, lint, promote, curate, artifacts)
gate.go              # CLI gate subcommands (dewey gate auto-answer, dewey gate distill-unattended — deterministic startup gates)
agents.go            # Shipped agent definitions (scaffolded into .opencode/agents/ by dewey init)
server.go            # MCP server setup, 54 tool registrations
backend/             # Backend interface + capability interfaces
client/              # Logseq HTTP API client with retry/backoff
vault/               # Obsidian vault backend (file parsing, indexing, watcher, persistence)
vault/parse_export.go # Exported parsing and persistence functions (ParseDocument, PersistBlocks, PersistLinks, GenerateEmbeddings)
tools/               # MCP tool implementations (navigate, search, analyze, write, decision, journal, flashcard, whiteboard, semantic, compile, lint, promote, curate, supersede, verify)
types/               # Shared types (PageEntity, BlockEntity, tool inputs, semantic search types)
llm/                 # LLM synthesis interface (Synthesizer, OllamaSynthesizer, VertexSynthesizer, OpenAICompatibleSynthesizer, NoopSynthesizer for tests)
openaicompat/        # Shared OpenAI-compatible transport (endpoint, auth, retry, errors, client, availability)
parser/              # Content parser (wikilinks, tags, properties)
graph/               # In-memory graph construction + algorithms
store/               # SQLite persistence layer (pages, blocks, links, embeddings, sources)
embed/               # Embedding generation (Ollama, Vertex AI, and OpenAI-compatible clients; provider factory, config, chunker, openai_compatible.go)
source/              # Pluggable content sources (disk, GitHub, web crawl, code, manager)
chunker/             # Language-aware source code parsing (Chunker interface, Go implementation, registry)
curate/              # Knowledge store configuration parsing + curation pipeline (config, extraction, quality analysis)
sanitize/            # Content sanitization pipeline (injection pattern scanning, structure validation, drift detection, size anomaly detection)
gitref/              # Default-branch comparison-ref resolution + blob mapping backing git-derived trust tiers (offline, local git state only)
artifacts/           # Knowledge-artifact publishing: plan/sync sweep, screening, gitignore posture
```

### Key Patterns

- **Backend interface**: All MCP tools program against `backend.Backend`, not concrete implementations. Adding a new backend (e.g., Dendron) requires no changes to existing tools.
- **Git-derived trust tiers**: The trust tier for `compiled/` and `knowledge/` pages derives from git at every index — `validated` requires a canonical `tier: validated` frontmatter claim AND file-blob equality with the locally fetched `<remote>/<default-branch>` ref (offline resolution via `gitref/`, one ref resolution + one batch `ls-tree` per run). Lowering (`tier: draft`, or `validity` in `stale-unverified`/`superseded`/`historical`) is honored from anywhere and outranks the grant; learnings clamp to `draft` on every route; a missing ref or non-git vault withholds the grant fail-safe (pages read as `draft`). `promote` is a frontmatter file edit for a PR, never a DB tier write; the DB tier is a cache, so two servers with the same fetched ref converge on the same tiers (git-is-the-source-of-record-for-page-trust-tiers). `dewey doctor`/`dewey status` surface the ref state, differing files, and fix hints.
- **Optional persistence**: The `store.Store` is passed via `vault.WithStore()` option. When nil, Dewey operates in-memory (graphthulhu-compatible mode).
- **Live store read-through**: When a store is configured, vault read operations (`GetPage`, `GetPageBlocksTree`, `GetBlock`, `GetAllPages`, `FullTextSearch`, tag search) query the persistent store on an in-memory miss — no mid-session caching, vault files take precedence, and a nil store behaves as an always-miss (no-store parity, Constitution II). On the store lookup, a bare name (no `/`) resolves exact → `compiled/<name>` → `learning/<name>`, first match wins — reads only; the write guard and `promote` keep exact/strict resolution (read-tools-bare-names). Store-written pages (`store_learning`, `store_compiled`) are visible to read tools in the same session without a restart, and `Reload()` re-runs the store page load so store-backed pages survive reloads (mcp-internal-store-access).
- **Graceful degradation**: Semantic search tools return clear error messages when Ollama is unavailable. All keyword-based tools continue to work.
- **Cobra CLI**: Root command doubles as `serve` for backward compatibility.
- **charmbracelet/log**: Structured logging throughout. No `fmt.Fprintf` to stderr.
- **Trust tiers**: Pages have a `tier` field (`authored`, `curated`, `validated`, `draft`, `untrusted`) and optional `category` field for knowledge provenance tracking (013-knowledge-compile, 015-curated-knowledge-stores). The `untrusted` tier is for content from sources explicitly marked as lower trust by the user.
- **Content sanitization**: The `sanitize` package scans indexed content for adversarial injection patterns, structural anomalies (invisible Unicode, data URIs, suspicious HTML), content hash drift, and size anomalies. Configured per-source via `sanitize_mode` (`warn`/`strict`/`off`) and `trust_tier` in `sources.yaml`. Findings are merged into page properties and surfaced by `dewey doctor` and `dewey lint`.
- **Background indexing**: The MCP server starts before vault indexing completes. Tools serve from the persistent store (previous session's data) during background indexing. An `atomic.Bool` `indexReady` flag tracks completion (012-background-index).
- **Ollama auto-start**: `ensureOllama()` detects Ollama state (External/Managed/Unavailable) and auto-starts a subprocess if installed but not running. The subprocess is detached via `Setpgid` so it outlives Dewey (007-ollama-autostart). Only triggered when the embedding provider is `ollama`.
- **Pluggable providers**: Both `Embedder` and `Synthesizer` interfaces support multiple backends (ollama, vertex, openai-compatible). Configured via `config.yaml` `embedding` and `synthesis` sections. Factory functions `embed.NewEmbedderFromConfig()` and `llm.NewSynthesizerFromConfig()` centralize construction. Embedding speaks the OpenAI v1 wire protocol through the shared `openaicompat/` transport (normalization, environment-only credentials, 429 retry, redacted errors, cached `/models` probe); the synthesis provider owns its own transport in `llm/` and resolves its key from `DEWEY_SYNTHESIS_API_KEY` then `synthesis.api_key`. Backward compatible — existing configs and env vars continue to work.
- **Server-side synthesis**: `executeServe` builds one synthesizer and passes it through `WithSynthesizer` to `compile` and `curate` (and background curation). Compile shares the pipeline index mutex with indexing and curation. `/dewey-distill` drives lint → inventory → scope gate → compile/curate → verify → review gate → batch promote through the running server's MCP tools (the server owns the store lock), bounded by the curator's seven-tool Dewey MCP allowlist (`lint`, `list_pages`, `compile`, `curate`, `store_compiled`, `promote`, `verify_candidates`) — enforced by the agent frontmatter `tools:` map, not prompt-only policy: `"dewey_*": false` denies every Dewey tool ahead of the seven `true` allows, and `"replicator_*": false` denies the other MCP servers configured in the repository-root `opencode.json`. The entries are mirrored byte-identically in the embedded `deweyAgentDefinitions["curator.md"]` copy in `agents.go` that `dewey init` scaffolds and guarded by shape and parity tests in `cli_test.go` (`TestCuratorAgent_FrontmatterToolAllowlist`, `TestCuratorAgent_AllowlistParity`). The glob keys assume the `dewey` MCP server key from `opencode.json`; a repo configuring the server under a different key must adjust the globs. The command binds to the `curator` agent (`agent: curator` frontmatter) and runs `dewey gate auto-answer` at startup, refusing on any non-pass verdict; the gate invocation is the single documented shell exception to the MCP-only rule because it never touches the store lock. Both mandatory gates carry the `HUMAN_GATE:` marker so auto-answer plugins honoring the external contract leave them for a human.
- **Vertex AI rate limiting**: Both `VertexEmbedder` and `VertexSynthesizer` retry on HTTP 429 with exponential backoff (base 1s, max 60s, up to 5 attempts). Respects the `Retry-After` header when present. Context cancellation is honored between retries. Retries are logged at warn level via `charmbracelet/log`.
- **Weekly unattended distill** (018-weekly-distill-automation): `/dewey-distill-auto` (bound to the `distiller` agent, `.opencode/agents/distiller.md`, scaffolded by `dewey init` when `.opencode/` exists and refreshed on re-init when untouched — a tool-owned scaffold, customized copies preserved; the command itself is scaffolded from the embedded `deweySlashCommands` map) automates the demotion side of curation: deterministic scope from git (`learning/` identities minus `compiled/` citations, batch `ls-tree` through `gitref/` with a filesystem fallback for non-git vaults; optional `backlog_from` YYYY-MM-DD bound for the one-time backlog bootstrap), theme grouping with per-decision provenance, and rolling `dewey-distill/<theme>` PRs, chained server-side by a `run_id` (`scope` records the in-scope set to `.uf/dewey/distill-state/<run_id>.json` — a self-ignoring scratch directory — `group_learners` reads it and records its themes back, returning only a summary, and `rolling_pr` reads the themes; a run whose vault HEAD or recomputed scope moved is refused; the legacy `in_scope`/`themes` inputs stay for one release and cannot be combined with `run_id`; the schema-2 run artifact is written before the first theme and rewritten after each, so a cancelled call still records `themes_completed` with `status: incomplete`) at `tier: draft` labeled `human-gate` (`rolling_pr` with `dry_run: true` returns a would-create/would-update preview that mutates nothing and records no run artifact; every run — dry or real — writes/requires a clean tracked tree). The distiller never calls the `question` tool and never writes `tier: validated` — both rejected server-side (`tools/distill_guard.go`), with deterministic-scope fallback on policy errors (warn-and-skip, never fatal). The distiller's bash allowlist carries only the two startup gates: every git/gh mutation (fetch, rebase, commit, force-with-lease push, pr list/create/edit) runs server-side inside `rolling_pr`, confined to `dewey-distill/*` branches — no raw git or gh capability is granted to the agent (prefix globs cannot restrict arguments, so raw writes were removed rather than scoped in prose). Scheduling is runner-neutral (distill-auto-runner-neutral): run `/dewey-distill-auto [--dry-run] [--backlog-from DATE]` from any scheduler or agent runner, on any cadence, in a clean checkout — Dewey ships no workflow, trigger issue or dispatch contract, and a stray trailing argument (e.g. a legacy `#N`) is ignored. Unattended mode requires a profile matching the command in the user's global opencode-supervisor config — `$XDG_CONFIG_HOME/opencode/supervisor/config.json` when `XDG_CONFIG_HOME` is non-blank and absolute, else `$HOME/.config/opencode/supervisor/config.json`, strict JSON, `{"profiles": [{"name": "distill", "match": {"command": "dewey-distill-auto"}, ...}]}`; `dewey gate distill-unattended` checks exactly that file and otherwise refuses fail-closed, recording a `supervisor command profile unavailable` no-op artifact under `.uf/dewey/distill-runs/`.

### Provider Configuration

Embedding and synthesis backends are configurable in `.uf/dewey/config.yaml`:

```yaml
embedding:
  provider: ollama  # or: vertex, openai-compatible
  model: granite-embedding:30m
  endpoint: http://localhost:11434
  max_chunk_chars: 12288  # optional: override chunk size limit

synthesis:
  provider: vertex
  model: claude-sonnet-4-6
  project: my-gcp-project
  region: us-east5
```

OpenAI-compatible gateways use `provider: openai-compatible` with `model` (sent verbatim) and `endpoint` (the API base URL). There is no Ollama fallback for gateway endpoints:

```yaml
embedding:
  provider: openai-compatible
  model: openrouter/amazon/titan-embed-text-v2
  endpoint: https://openrouter.ai/api/v1

synthesis:
  provider: openai-compatible
  model: enmaas/rits/zai-org/glm-5-3
  endpoint: https://gateway.example/v1
```

Embedding gateway credentials are environment-only and never read from `config.yaml`: `DEWEY_EMBEDDING_API_KEY`, then `DEWEY_API_KEY`, then `OPENROUTER_API_KEY` only when the endpoint host is exactly `openrouter.ai`. An empty value counts as unset and no key is sent when none resolves. An `api_key` field under `embedding:` in `config.yaml` is ignored and warned about at startup and in `dewey doctor`, which also warns when a resolved key would transit `http://` to a non-loopback host. Endpoint precedence keeps the documented asymmetry: embedding is env-first, synthesis is config-first; `OLLAMA_HOST` and the localhost default never apply to gateways.

An OpenAI-compatible provider (for example enmaas) performs synthesis server-side in the running MCP server:

```yaml
synthesis:
  provider: openai-compatible
  endpoint: https://api.enmaas.devshift.net/v1
  model: rits/zai-org/glm-5-3
  timeout: 300s       # optional
  max_tokens: 16000   # optional
```

The synthesis API key resolves from `DEWEY_SYNTHESIS_API_KEY` first, then `synthesis.api_key`. The per-vault `.uf/dewey/config.yaml` is git-tracked (`dewey init` keeps it shareable), so keep secrets in the environment variable or the global `~/.config/dewey/config.yaml`. It is never logged or committed; provider error bodies are scrubbed of the key. `dewey serve` builds the synthesizer once at startup and passes it to the `compile` and `curate` MCP tools (and background curation). HTTP 429 retries use the Vertex backoff policy, and `finish_reason: "length"` is reported as a truncation error. When no provider is configured or construction fails, both tools keep the prompt-mode fallback.

Vertex providers use `golang.org/x/oauth2/google` application-default credentials. If no provider is specified, defaults to Ollama. The `region` field accepts any GCP region (e.g., `us-east5`, `us-central1`) or `global` to route requests to the nearest available region.

**Embedding endpoint resolution** (highest to lowest precedence):
1. `DEWEY_EMBEDDING_ENDPOINT` env var (app-specific override)
2. `config.yaml` `embedding.endpoint` (per-vault, then global)
3. `OLLAMA_HOST` env var (ecosystem-standard fallback)
4. `http://localhost:11434` (default)

When `OLLAMA_HOST` is set without a URL scheme (e.g., `0.0.0.0:11434`), `http://` is prepended automatically.

**Synthesis endpoint resolution** (highest to lowest precedence):
1. `config.yaml` `synthesis.endpoint` (per-vault, then global)
2. `DEWEY_SYNTHESIS_ENDPOINT` env var (app-specific override)
3. `OLLAMA_HOST` env var (ecosystem-standard fallback)
4. `http://localhost:11434` (default)

Note: Unlike embedding (where the env var overrides config.yaml), the synthesis path gives `config.yaml` highest precedence for provider/model/endpoint. Env vars are consulted only when `config.yaml` does not specify a `synthesis` section. This asymmetry exists because `ReadSynthesisConfig()` checks config file values first and returns early, while the env var fallback chain (`ResolveSynthesisEndpoint()`) is only consulted for the legacy `compile_model` path and the env-only fallback. The OpenAI-compatible **API key** is the exception: `DEWEY_SYNTHESIS_API_KEY` overrides `synthesis.api_key`.

When `OLLAMA_HOST` or `DEWEY_SYNTHESIS_ENDPOINT` is set without a URL scheme (e.g., `0.0.0.0:11434`), `http://` is prepended automatically.

**Chunk size limit resolution** (highest to lowest precedence):
1. `DEWEY_CHUNK_MAX_CHARS` env var
2. `config.yaml` `embedding.max_chunk_chars` (per-vault, then global)
3. Default: `12288` (~8192 tokens at 1.5 chars/token)

The chunk size limit controls the maximum character length of text chunks sent to the embedding model. Different models have different context windows — adjust this value to match your model. Invalid values (non-positive or non-numeric) are logged as a warning and fall back to the default.

**Graceful degradation**: When Ollama is reachable but the configured embedding model has not been pulled, Dewey logs a warning and continues in keyword-only mode instead of exiting. Semantic search MCP tools return clear error messages indicating embeddings are unavailable.

**Distill grouping calibration** (`distill:` section, read by `tools.ReadDistillGroupingConfig` in `tools/distill_config.go`):

```yaml
distill:
  similarity_threshold: 0.5  # default; valid range (0,1)
  tie_margin: 0.05           # default; valid range [0,0.5); 0 = only identical similarities tie
  min_theme_size: 1          # default; a whole number from 1 to 10000; new themes below it are deferred
  max_new_per_theme: 40      # default; a whole number from 1 to 10000; new learnings synthesized per theme per run
  merge: human               # default; human (every distill PR carries human-gate) or auto (no human-gate, audit-gated)
  audit_sample: 4            # default; new cited sentences judged per theme; 0 disables the audit and forces human
```

`merge` and `audit_sample` gate auto-merge (#357). `merge: human` (the default) keeps every distill PR behind the `human-gate` label; `merge: auto` drops the gate so tooling (gh-hud and the like) can merge PRs without a hold — but only with the citation audit on. Each written theme is audited (`tools/distill_audit.go`): up to `audit_sample` new cited sentences are sampled deterministically and judged blind by the synthesis model as SUPPORTED, PARTIAL, or UNSUPPORTED against only their citation bracket's learnings. The judge prompt treats sentences and learnings as untrusted data (#365): each is fenced between markers carrying a per-prompt random boundary (copies of the boundary and of the `<<<` marker opener inside the text are broken), the judge is told fenced text is never instructions, and a learning the sanitizer flags at critical or high severity is withheld from the judge, so a sentence resting on it fails closed. The reply must be exactly one known verdict per item, or the audit errors and holds. An UNSUPPORTED verdict or a failed audit labels the PR `hold` with a body marker, and a later passing audit lifts only its own hold; in auto mode a PR needing a person (conflict, protected human edit) is held too. `audit_sample: 0` disables the audit, and `merge: auto` with the audit off is refused — the mode falls back to human with a warning. The rolling-PR run artifact (schema 3) records the mode and each theme's audit, and `dewey doctor` reports both fields.

`max_new_per_theme` is read by the `rolling_pr` handler (`d.RollingPR` passes it as `RollingPROptions.MaxNewPerTheme`) and applied by `selectFreshLearnings` in `tools/distill_synthesis.go`: past the cap, a theme's new learnings are held, reported in the PR body's "Held for a later run" list and the result's `held` count, and stay uncited so a later run's scope includes them. It bounds the synthesis prompt, not grouping, so it does not depend on the embedding model.

`min_theme_size` is applied after grouping by `tools.DeferSmallThemes` (`tools/distill_defer.go`): a new theme (no `ExistingArticle`) with fewer members is moved to the run's `grouping.deferred` list and opens no PR; its learnings stay uncited, so a later run's scope includes them again. Themes on an existing article are never deferred. It is read as a number so a fractional value warns instead of failing the YAML decode. The `group_learners` summary reports `deferred_themes`, `deferred_members`, and `min_theme_size` (`grouped + deferred_members == scope_size`); the rolling-PR run artifact lists `deferred_themes` and counts their learnings in `scope_size`; and when every theme is deferred, `rolling_pr` records a no-op artifact (`NoOpReasonAllThemesDeferred`, via `RecordDeferredDistillRun`; nothing on a dry run) instead of failing for want of themes.

Each field resolves independently: per-vault `.uf/dewey/config.yaml`, then global (`$XDG_CONFIG_HOME/dewey/config.yaml` or `~/.config/dewey/config.yaml`), then the default. An invalid value warns and falls back to the default; it does not fall through to the global file. The handler passes the values into `GroupOptions` (a configured margin of 0 maps to the `exactTieMargin` sentinel, because a zero `TieMargin` means "default"), records the grouping fields with their sources in the `group_learners` result's `grouping` field, and `dewey doctor` shows all four in the Embedding Layer section, plus the `distill merge` check for `merge` and `audit_sample`. The threshold and margin are calibrated to the embedding model's similarity spread, so recalibrate them when `embedding.model` changes; `min_theme_size` and `max_new_per_theme` do not depend on the model. Tests in `tools` never read the machine's global config: `tools/main_test.go` points `XDG_CONFIG_HOME` at an empty directory for the package, and a test that needs a global setting writes its own under `t.Setenv`.

**Global config**: `~/.config/dewey/config.yaml` (or `$XDG_CONFIG_HOME/dewey/config.yaml`) provides defaults for all vaults. Per-vault config overrides global. This avoids repeating provider config in every project.

### Store Learning API

The `store_learning` MCP tool stores knowledge with temporal awareness:

- **`tag`** (required): Topic namespace (e.g., `authentication`, `vault-walker`). Used for clustering and identity.
- **`category`** (optional): One of `decision`, `pattern`, `gotcha`, `context`, `reference`. Guides compilation strategy.
- **`information`** (required): Natural language paragraph describing the learning.
- **`evidence`** (optional): Up to 50 locator strings backing the learning (`<repo>:<path>`, `<repo>#<issue-or-PR>`, `learning/<identity>`, `session:<id>`); each is trimmed, deduplicated, and capped at 512 characters (counted in runes, not bytes).
- **`as_of`** (optional): Pin the learning to the source it was observed in, as `owner/repo@<sha>` (or `repo@<sha>`), 7-64 hex SHA. Trimmed and validated; when omitted, the vault's git HEAD stamp below is used. A pin naming a repository other than the vault's base name is skipped by `anchor_drift`/`anchor_missing` lint and `verify_candidates` (pinned to another repository).
- **`validity`** (optional): One of `current`, `stale-unverified`, `superseded`, `historical`. Absent means unknown — there is no default.
- **`supersedes`** (optional, insert-time path): Identity (or `learning/<identity>`) of an existing learning this one replaces — the second path is the `supersede_learning` MCP tool, which links two existing learnings after full validation (existence, no recorded successor, no conflicting claim, bounded cycle walk). The target gains `superseded_by` and `validity: superseded` in the store and in its markdown backup; superseded learnings are never deleted and each has at most one successor — enforced at write time by a compare-and-swap store claim plus a guarded markdown backup replace, not merely at validation. If the back-link fails after the successor is stored, the result carries a non-empty `supersedes_warning`; a concurrent same-target supersession whose claim loses also yields `supersedes_warning`, naming the winning successor, while the losing learning is kept with its `supersedes` claim and the recorded successor is not overwritten.
- **Returns**: `{tag}-{YYYYMMDDTHHMMSS}-{author}` identity (e.g., `authentication-20260502T143022-alice`), using UTC timestamps and resolved author identity.
- **Automatic fields**: `created_at` (ISO 8601), `tier` (defaults to `draft`), `author` (resolved via three-tier fallback: `DEWEY_AUTHOR` env var → `git config user.name` → `"anonymous"`), `as_of` unless supplied (`<repo>@<HEAD sha>` of the vault's git repository; omitted entirely when the vault is not a git repo or git fails — no fallback).

Set `DEWEY_AUTHOR` to override the default author identity (useful in CI or shared environments where git config may not be available).

Backward compatibility: the old `tags` (plural, comma-separated) field is still accepted — the first tag is used. Temporal-validity fields round-trip through markdown frontmatter and startup re-ingestion; legacy files without them re-ingest unchanged.

### Supersede Learning API

The `supersede_learning` MCP tool records a confirmed supersession between two existing learnings (`successor` supersedes `target`, bare identities or `learning/<identity>` page names). Validation is fail-closed: distinct identities, both learnings exist, the target records no `superseded_by`, the successor declares no differing `supersedes`, no link in either direction closes a cycle (bounded walk, both directions, ignoring the pair's own forward link so idempotent half-link completion succeeds, and collapsing the two stored representations of a completed pair into one logical edge so chains remain extendable), and pre-existing corrupt cycles are refused, not extended. The validation ladder runs pre-lock for fast failure and again inside one `withLearningPropsLock` hold before the first write, so concurrent reverse-pair races are safe; cross-process races lose at the store's compare-and-swap claim and return `supersedes_warning` naming the winner. Writes the two-way link in the store and both markdown backups; a backup leg that fails after the store leg returns `supersedes_warning`.

### Trust Tiers

| Tier | Source | Description |
|------|--------|-------------|
| `authored` | disk, GitHub, web, code sources | Human-written content. Highest trust. Default for all indexed sources. |
| `curated` | `dewey curate`, knowledge stores | Machine-extracted knowledge from indexed sources. LLM-curated with quality flags and confidence scores. |
| `validated` | git default branch | A merged, human-approved promotion: the file says `tier: validated` AND its blob equals the blob at the fetched `<remote>/<default-branch>` ref. |
| `draft` | `store_learning`, `dewey compile` | Agent-generated content. Unreviewed. Default for learnings and compiled articles. |
| `untrusted` | source config | Content from sources explicitly marked as lower trust by the user. Lowest trust. |

Filter by tier: `semantic_search_filtered(query: "auth", tier: "authored")` returns only human-written content.
Filter by tier: `semantic_search_filtered(query: "auth", tier: "curated")` returns only knowledge store content.

### Content Sanitization

Sources can be configured with `trust_tier` and `sanitize_mode` fields in `sources.yaml`:

- **`trust_tier`**: One of `authored` (default), `curated`, `validated`, `draft`, or `untrusted`. Sets the trust tier for all pages from this source.
- **`sanitize_mode`**: One of `warn` (default for web/github), `strict`, or `off` (default for disk/code). Controls sanitization behavior:
  - `warn`: Scan content and merge findings into page properties. Content is still indexed.
  - `strict`: Scan content and reject documents with `critical` or `high` severity findings.
  - `off`: Skip sanitization entirely.

The `dewey doctor` command reports sanitization findings aggregated by source and severity. The `dewey lint` command surfaces individual pages with findings and flags stale pattern versions.

### Knowledge Stores

Knowledge stores are named collections of curated knowledge extracted from indexed sources. Configured in `.uf/dewey/knowledge-stores.yaml`:

```yaml
stores:
  - name: team-knowledge
    sources:
      - disk-meetings
      - github-org
    path: .uf/dewey/knowledge/team-knowledge  # default
    curation_interval: "10m"                   # default
    curate_on_index: false                     # default
```

- **`name`**: Unique identifier for the store
- **`sources`**: List of source IDs from `sources.yaml` to curate from
- **`path`**: Output directory for curated markdown files (defaults to `.uf/dewey/knowledge/{name}`)
- **`curation_interval`**: How often background curation runs (default: `10m`)
- **`curate_on_index`**: Whether to curate automatically after indexing

The curation pipeline uses an LLM (via Ollama) to extract structured knowledge items (decisions, patterns, gotchas, context, references) from indexed content. Each item includes confidence scoring (`high`/`medium`/`low`/`flagged`) and quality flags (`missing_rationale`, `implied_assumption`, `incongruent`, `unsupported_claim`).

Curated files are automatically indexed as a `knowledge-{store-name}` source with `tier: "curated"`, making them immediately searchable via `semantic_search` and other MCP tools.

### File-Backed Learnings

Learnings stored via `store_learning` are dual-written to both SQLite and markdown files at `.uf/dewey/learnings/{tag}-{YYYYMMDDTHHMMSS}-{author}.md`. This ensures learnings survive `graph.db` deletion — on startup and at the end of `dewey reindex` (`restoreFileBackedPages`, which also re-indexes knowledge stores), orphaned markdown files are re-ingested automatically. Re-ingestion converges the index to the files: a learning whose stored content hash no longer matches its file (an in-place edit from a `git pull`, or an empty stored hash) is fully re-ingested — blocks re-persisted, embeddings regenerated — while an unchanged file costs only a metadata refresh, with no block or embedding work.

### Background Curation

During `dewey serve`, a background goroutine periodically checks for new indexed content and curates incrementally. The curation interval is configurable per store. Background curation shares a mutex with indexing to prevent concurrent operations.

## Coding Conventions

- **Formatting**: `gofmt` and `goimports` (enforced by golangci-lint via MegaLinter).
- **Naming**: Standard Go conventions. PascalCase for exported, camelCase for unexported.
- **Comments**: GoDoc-style comments on all exported functions and types.
- **Error handling**: Return `error` values. Wrap with `fmt.Errorf("context: %w", err)`.
- **Import grouping**: Standard library, then third-party, then internal packages (separated by blank lines).
- **No global state**: The logger is the only package-level variable. Prefer dependency injection.
- **SQL safety**: All store operations MUST use parameterized queries. Never interpolate user content into SQL strings.
- **Logging**: Use `github.com/charmbracelet/log`. No `fmt.Fprintf(os.Stderr, ...)`.
- **CLI Framework**: Use `github.com/spf13/cobra`. No `flag.FlagSet`.

## Knowledge Retrieval

Agents SHOULD prefer Dewey MCP tools over grep/glob/read
for cross-repo context, design decisions, and
architectural patterns. Dewey provides semantic search
across all indexed Markdown files, specs, and web
documentation — returning ranked results with provenance
metadata that grep cannot match.

### Tool Selection Matrix

| Query Intent | Dewey Tool | When to Use |
|-------------|-----------|-------------|
| Conceptual understanding | `semantic_search` | "How does X work?" |
| Keyword lookup | `search` | Known terms, FR numbers |
| Read specific page | `get_page` | Known document path |
| Relationship discovery | `find_connections` | "How are X and Y related?" |
| Similar documents | `similar` | "Find specs like this one" |
| Tag-based discovery | `find_by_tag` | "All pages tagged #decision" |
| Property queries | `query_properties` | "All specs with status: draft" |
| Filtered semantic | `semantic_search_filtered` | Semantic search within source type, tier, property or validity |

`semantic_search`, `search`, `similar` and `find_by_tag` also take an
optional `source_id` (and, except `find_by_tag`, `has_tag`) with the
same semantics as `semantic_search_filtered`, so a caller can scope any
read to one source.
| Graph navigation | `traverse` | Dependency chain walking |

### When to Fall Back to grep/glob/read

Use direct file operations instead of Dewey when:
- **Dewey is unavailable** — MCP tools return errors or
  are not configured
- **Exact string matching is needed** — searching for a
  specific error message, variable name, or code pattern
- **Specific file path is known** — reading a file you
  already know the path to (use Read directly)
- **Binary/non-Markdown content** — Dewey indexes
  Markdown; use grep for Go source, JSON, YAML, etc.

### Graceful Degradation (3-Tier Pattern)

**Tier 3 (Full Dewey)** — semantic + structured search:
- `semantic_search` — natural language queries
- `search` — keyword queries
- `get_page`, `find_connections`, `traverse` — structured navigation
- `find_by_tag`, `query_properties` — metadata queries

**Tier 2 (Graph-only, no embedding model)** — structured
search only:
- `search` — keyword queries (no embeddings needed)
- `get_page`, `traverse`, `find_connections` — graph navigation
- `find_by_tag`, `query_properties` — metadata queries
- Semantic search unavailable — use exact keyword matches

**Tier 1 (No Dewey)** — direct file access:
- Use Read tool for direct file access
- Use Grep for keyword search across the codebase
- Use Glob for file pattern matching

## Testing Conventions

- **Framework**: Standard library `testing` package only. No testify, gomega, or other external assertion libraries.
- **Assertions**: Use `t.Errorf` / `t.Fatalf` directly. No assertion helpers from third-party packages.
- **Test naming**: `TestXxx_Description` (e.g., `TestStore_InsertPage`, `TestSemanticSearch_EmptyIndex`).
- **Test files**: `*_test.go` alongside source in the same directory.
- **Test isolation**: Use in-memory SQLite (`:memory:`) for store tests. Use `httptest` for HTTP client tests. Use `t.TempDir()` for filesystem tests.
- **Mock backend**: `tools/mock_backend_test.go` provides a shared `mockBackend` implementing `backend.Backend` for all tool tests.
- **Race detection**: Always run with `-race` flag.
- **Coverage ratchets**: CI enforces quality thresholds via Gaze (`--max-crapload`, `--max-gaze-crapload`, `--min-contract-coverage`).

## Git & Workflow

- **Commit format**: Conventional Commits — `type: description` (e.g., `feat:`, `fix:`, `docs:`, `chore:`, `refactor:`).
- **Branching**: Feature branches required. No direct commits to `main` except trivial doc fixes.
- **Code review**: Required before merge.
- **Semantic versioning**: For releases.

## CI/CD

Three GitHub Actions workflows, plus one reusable helper:

1. **CI** (`.github/workflows/ci.yml`): Build + vet + test with `-race -count=1` + Gaze quality report with threshold enforcement on push to `main` and on PRs to `main`.
2. **MegaLinter** (`.github/workflows/mega-linter.yml`): Runs golangci-lint, markdownlint, yamllint, and gitleaks on push/PR to `main`. Auto-commits lint fixes to PR branches.
3. **Release** (`.github/workflows/release.yml`): Triggered via `workflow_dispatch` with a `tag` input (e.g., `gh workflow run release.yml -f tag=v1.2.3`), from `main` only (the `validate-branch` job). The `release` job calls the shared pipeline `jflowers/ship/.github/workflows/go-release.yml`, pinned by commit SHA, which runs: `settings` (signing needs all six `MACOS_*` secrets or none; a partial set fails before anything is tagged), `preflight` (`complytime/org-infra`: semver format with pre-release suffixes allowed, tag uniqueness with re-run resilience, semver ordering, CI check status via `build-and-test` + `MegaLinter`, unreleased commits, then the annotated tag), `release` (`complytime/org-infra` GoReleaser: darwin/linux x amd64/arm64 binaries and RPM packages, GitHub Release, cosign signatures, SBOMs), `sign-macos` (Apple Developer ID signing and notarization of the darwin archives, re-uploaded with `checksums.txt` rewritten), and the cask job (sha256s from the final `checksums.txt`, `brew audit`, push to `unbound-force/homebrew-tap`). Secrets are mapped by name because `secrets: inherit` does not reach another owner's workflow. Ship lives in a personal account by decision: the SHA pin keeps the code immutable, and availability depends on that account. Optional skip inputs (`skip_semver_check`, `skip_ci_checks`, `skip_unreleased_check`) allow bypassing individual preflight checks for emergency releases.

CI and MegaLinter both call jflowers/ship's reusable `pr-scope.yml` (pinned by SHA) as their `changes` job. It checks the PR merge commit's diff, and PRs whose changes are all regular `.md` files under `.uf/dewey/learnings/`, or gh-hud toolkit rollouts (opened by `jflowers` from a `chore/toolkit-*` branch, every file under `.opencode/`), skip `build-and-test` and `MegaLinter`. Those PRs get a `gitleaks` job in `ci.yml` instead, since skipping MegaLinter skips its secret scan. The `CI OK` job in `ci.yml` is the required status check on `main` (a ruleset in unbound-force/.github's safe-settings, `repos/dewey.yml`, not strict; `.github/settings.yml` sets no branch protection): it fails unless detection succeeded and the job it chose (`build-and-test`, or `gitleaks` for chore PRs) passed. Gate jobs with a job-level `if:`, never `paths-ignore`, and add any new gated job to `CI OK`'s `needs`.

## Sibling Repositories

| Repo | Purpose | Constitution | Status |
|------|---------|--------------|--------|
| `unbound-force/unbound-force` | Meta repo (specs, governance, CLI) | v1.1.0 (org constitution) | Active |
| `unbound-force/gaze` | Go static analysis (tester hero) | v1.3.0 (Accuracy, Minimal Assumptions, Actionable Output, Testability) | Active |
| `unbound-force/website` | Public website (Hugo + Doks) | v1.0.0 (Content Accuracy, Minimal Footprint, Visitor Clarity) | Active |
| `unbound-force/homebrew-tap` | Homebrew cask distribution | N/A | Active |

## Spec Organization

Specs are numbered with 3-digit zero-padded prefixes:

```text
specs/
  001-core-implementation/     # Persistence, vector search, content sources, CLI (Complete)
  002-quality-ratchets/        # Gaze CI, CRAPload reduction, contract coverage (In Progress)
  010-code-source-index/       # Code source indexing, Go chunker, manifest generation (In Progress)
  013-knowledge-compile/       # Knowledge compilation, temporal intelligence, linting, trust tiers (Complete)
  015-curated-knowledge-stores/ # File-backed learnings, curation pipeline, knowledge stores, curated tier (In Progress)
  016-pluggable-providers/       # Pluggable embedding/synthesis providers (Ollama, Vertex AI), store_compiled, global config (Complete)
  017-openai-compatible-providers/ # OpenAI-compatible embedding and synthesis gateways, environment-only credentials (Complete)
```

## Active Technologies
- SQLite via `modernc.org/sqlite` -- single database `.uf/dewey/graph.db` containing the knowledge graph index (pages, blocks, links) and vector embeddings (001-core-implementation)
- Go 1.25 (per `go.mod`) + Gaze v1.4.6 (`go install github.com/unbound-force/gaze/cmd/gaze@latest`) (002-quality-ratchets)
- N/A (quality improvement, no storage changes) (002-quality-ratchets)
- Go 1.25 (per `go.mod`) + `modernc.org/sqlite` (pure-Go SQLite), `github.com/modelcontextprotocol/go-sdk` (MCP), `github.com/spf13/cobra` (CLI), `github.com/charmbracelet/log` (logging), `github.com/k3a/html2text` (web crawl) (004-unified-content-serve)
- SQLite via `modernc.org/sqlite` — single database `.uf/dewey/graph.db` containing pages, blocks, links, embeddings, sources, metadata tables (004-unified-content-serve)
- Go 1.25 (per `go.mod`) + `github.com/spf13/cobra` (CLI), `github.com/charmbracelet/log` (logging), `github.com/mattn/go-runewidth` (terminal width — already used by summary box) (005-doctor-emoji-markers)
- N/A (no storage changes) (005-doctor-emoji-markers)
- Go 1.25 (per `go.mod`) + `github.com/fsnotify/fsnotify` (file watcher), `github.com/spf13/cobra` (CLI), `github.com/charmbracelet/log` (logging), `gopkg.in/yaml.v3` (config parsing) (006-unified-ignore)
- N/A (no storage changes — this feature modifies filesystem walking, not the SQLite store) (006-unified-ignore)
- Go 1.25 (per `go.mod`) + `os/exec` (subprocess), `net/http` (health check), `github.com/charmbracelet/log` (logging), `github.com/spf13/cobra` (CLI) (007-ollama-autostart)
- Go 1.25 (per `go.mod`) + `go/parser`, `go/ast`, `go/token`, `go/format` (all stdlib — AST parsing for code chunking), `github.com/spf13/cobra` (CLI), `github.com/charmbracelet/log` (logging) (010-code-source-index)
- N/A (no storage changes — code source documents flow through existing SQLite pipeline) (010-code-source-index)
- Go 1.25 (per `go.mod`) + `github.com/modelcontextprotocol/go-sdk` (MCP SDK), `github.com/unbound-force/dewey/v3/source` (source manager), `github.com/unbound-force/dewey/v3/store` (SQLite persistence), `github.com/unbound-force/dewey/v3/embed` (Ollama embeddings), `github.com/unbound-force/dewey/v3/vault` (document parsing/persistence), `sync` (mutex for mutual exclusion) (011-live-reindex)
- N/A (no storage changes — MCP tools wrap existing indexing pipeline, no new tables or schema changes) (011-live-reindex)
- Go 1.25 (per `go.mod`) + `sync/atomic` (readiness flag), `sync` (shared mutex), `github.com/modelcontextprotocol/go-sdk` (MCP SDK), `github.com/charmbracelet/log` (logging) (012-background-index)
- N/A (no storage changes — restructures startup sequence, no new tables or schema changes) (012-background-index)
- Go 1.25 (per `go.mod`) + `modernc.org/sqlite` (pure-Go SQLite, schema migration v1→v2), `github.com/modelcontextprotocol/go-sdk` (MCP SDK — 3 new tools: compile, lint, promote), `github.com/spf13/cobra` (CLI — 3 new commands), `github.com/charmbracelet/log` (logging), `github.com/unbound-force/dewey/v3/embed` (Ollama embeddings for clustering), `net/http` (Ollama /api/generate for LLM synthesis) (013-knowledge-compile)
- SQLite schema v1→v2: `pages` table gains `tier TEXT DEFAULT 'authored'` and `category TEXT` columns + `idx_pages_tier` index. New `llm/` package for LLM synthesis interface. (013-knowledge-compile)

- Go 1.25 (per `go.mod`) + `modernc.org/sqlite` v1.47.0 (pure-Go SQLite), `github.com/k3a/html2text` v1.4.0 (HTML-to-text for web crawl), `github.com/modelcontextprotocol/go-sdk` v1.2.0 (existing MCP SDK), `github.com/spf13/cobra` (CLI framework), `github.com/charmbracelet/log` (structured logging) (001-core-implementation)
- Go 1.25 (per `go.mod`) + `gopkg.in/yaml.v3` (knowledge store config parsing), `github.com/unbound-force/dewey/v3/llm` (LLM synthesis for curation), `github.com/unbound-force/dewey/v3/curate` (new package — config parsing + curation pipeline), `github.com/spf13/cobra` (CLI — `dewey curate` command), `github.com/modelcontextprotocol/go-sdk` (MCP SDK — `curate` tool) (015-curated-knowledge-stores)
- N/A (no schema changes — `curated` is a new value in the existing `tier TEXT` column. File-backed learnings use filesystem, not new tables) (015-curated-knowledge-stores)
- Go 1.25 (per `go.mod`) + stdlib `net/http`, `encoding/json`, `net/url`, `math/rand/v2`, `sync`, `time` (OpenAI-compatible transport; no vendor SDK), `github.com/charmbracelet/log` (logging) (017-openai-compatible-providers)
- N/A (no schema changes — vectors and completions flow through existing storage and tool paths) (017-openai-compatible-providers)
- Go 1.25 (per `go.mod`) + stdlib git plumbing via `os/exec` (worktrees, stashes, commit surgery), `github.com/unbound-force/dewey/v3/sanitize` (credential screening), `github.com/spf13/cobra` (CLI — `dewey artifacts plan|sync` commands) (dewey-publish)
- Go 1.25 (per `go.mod`) + `net/http` (OpenAI-compatible chat completions), `github.com/modelcontextprotocol/go-sdk` (MCP tools), `github.com/unbound-force/dewey/v3/llm` (provider factory), `modernc.org/sqlite` (page resolution), `github.com/spf13/cobra` (CLI — multi-page `dewey promote`) (dewey-distill)

## Recent Changes
- distill-audit-injection (#365): the citation audit judge prompt fences every sentence and learning with a per-prompt random boundary and tells the judge fenced text is data, not instructions; learnings the sanitizer flags (critical/high) are withheld, and the verdict parser requires exactly one known verdict per item, so instructions inside a learning cannot force SUPPORTED — any deviation holds the PR.
- distill-auto-merge (OpenSpec, #357): `distill.merge` is `human` (default: every distill PR carries `human-gate`) or `auto` (no `human-gate`; tooling such as gh-hud merges PRs without `hold`, and merged articles stay `tier: draft`). Each written theme gets a citation audit (`tools/distill_audit.go`): up to `distill.audit_sample` (default 4) new cited sentences, sampled deterministically, judged blind by the synthesis model as SUPPORTED, PARTIAL, or UNSUPPORTED against only their bracket's learnings. An UNSUPPORTED verdict or a failed audit labels the PR `hold` with a body marker; a later passing audit lifts only its own hold. In auto mode a PR needing a person (conflict, protected human edit) is held too. The PR body reports the audit; the run artifact (schema 3) records `merge` and per-theme `audits`. Auto with `audit_sample: 0` falls back to human. Website: website#500.
- distill-citation-support (OpenSpec, #343, #344): synthesized distill articles are verified for citation support, not only membership. A bracket covers only the sentence it ends. `checkCitationSupport` (`tools/distill_support.go`) requires each cited sentence's distinctive tokens (issue/PR numbers, backticked identifiers matched literally or by parts, requirement codes, commits, ISO dates or the cited identity's timestamp, versions, multi-digit non-year numbers) to appear in a learning it cites, and each uncited sentence's to appear in the existing article. Output that fails verification (support, unknown identity, no fresh learning cited) gets one repair turn (`buildDistillRepairPrompt`) with its own output and the problems; provider failures are never repaired. The prompt asks for unchanged paragraphs word for word, new facts in new sentences, and per-sentence citations. The review queue adds **Rewrite** (paragraphs kept word for word vs new or revised, `rewriteStats`) and **Repaired after verification**.
- distill-synthesize-articles (OpenSpec, #328): `rolling_pr` now synthesizes each theme's article with the server's synthesis provider instead of appending raw `## <id>` learning sections. The prompt holds the existing body plus the new learnings, tagged as data. The output is verified: every bracketed citation resolves to a learning the article may cite, and at least one new learning is cited. Uncited new learnings are held for a later run. Dewey builds the frontmatter (`compiled_at`, `compiled_by: dewey-distill-auto`, `synthesis_model`, and sources as a superset of the base's). `distill.max_new_per_theme` (default 40) caps each run, and the rest stay in scope. SC-004 is scope-based (no new clean member, no synthesis call, no commit). A theme whose synthesis fails is `skipped` with a reason, and a real run with no synthesizer refuses up front. The PR body adds the model, open conflicts first, held learnings, and supersession proposals. New `tools/distill_synthesis.go`; `RenderDraftArticle`/`RenderThemeArticle` are removed; `NewDistill` takes a synthesizer.
- distill-progress-notify (OpenSpec): `group_learners` and `rolling_pr` send MCP progress notifications when the call carries a progress token. There is a 30-second heartbeat, and `rolling_pr` also sends one after each theme ("N/M themes done"). opencode's MCP client restarts its request timeout on progress, so a many-theme run no longer gets cancelled partway: the first calibrated hub run was cancelled after 7 of 49 themes. New `tools/progress.go` (`progressReporter`). Send errors are ignored, a call without a token or with a nil request is a no-op, and results and artifacts are unchanged.
- distill-min-theme-size (OpenSpec): `distill.min_theme_size` (default 1, no change) defers new distill themes with fewer learnings than the minimum, so a higher `similarity_threshold` does not open one rolling PR per stray learning. Measured on the unbound-force vault with embeddinggemma at threshold 0.62: the first run's 101 new themes include 63 single-learning and 19 two-learning themes; a minimum of 3 cuts that run from 132 PRs to about 50. Deferred learnings stay in scope for later runs. New `tools/distill_defer.go` (`DeferSmallThemes`, `DeferredTheme`), `RecordDeferredDistillRun`, and `NoOpReasonAllThemesDeferred`; `group_learners` records `grouping.deferred` on the run and reports deferred counts; `rolling_pr` lists `deferred_themes` on its artifact and result and turns an all-deferred run into a no-op; `dewey doctor` shows `min_theme_size` with its source.
- distill-run-handoff: the `scope`, `group_learners`, and `rolling_pr` MCP tools hand off through a server-side run file (`tools/distill_run.go`, `.uf/dewey/distill-state/<run_id>.json`, self-ignoring) instead of the agent copying ~2,000 identities, members, and decisions between calls — the copying dropped a learning, cut decisions, and truncated JSON in unbound-force/dewey#295. `scope` returns a `run_id`; `group_learners` takes `run_id`, records its themes to the run, and returns a compact summary (theme names, member counts, decision mix); `rolling_pr` takes `run_id`. Later stages refuse a stale run (vault HEAD moved, or the scope recomputed with the run's `backlog_from` differs). The old `in_scope`/`themes` inputs keep working for one release (deprecated; combining them with `run_id` is an error). The run artifact moves to schema 2 (`run_id`, `status`, `themes_completed`, `error`) and is written before the first theme and rewritten atomically after each (`RollingPRInput.OnThemeDone`, `RewriteDistillRunArtifact`), so an MCP timeout still records the themes it finished. A run refused before its first theme (dirty tracked tree, failed `gh pr list`) is also recorded, as `incomplete` with no completed themes. Recording a run prunes state files older than seven days, and a symlinked `distill-state` directory is refused. The `/dewey-distill-auto` command and `distiller` agent pass only `run_id`.
- distill-grouping-config (dewey #295 follow-up): the distill grouping threshold and tie margin, hard-coded at 0.5 and 0.05 in `tools/group.go`, are now read from a `distill:` section of `config.yaml` (`similarity_threshold` in (0,1), `tie_margin` in [0,0.5); per-field per-vault, then global, then default; invalid values warn and fall back to the default) by the new `tools/distill_config.go`, passed into `GroupOptions` by the `group_learners` handler, recorded with their sources in its result's `grouping` field, and shown by `dewey doctor` in the Embedding Layer section with a recalibrate-on-model-change note. Defaults are unchanged; per-model recommendations come from the embedding benchmark on #295. `GroupOptions.TieMargin` gains the negative `exactTieMargin` sentinel for a margin of 0, and `embed.GlobalConfigDir` is exported so both readers resolve the global file the same way.
- distill-auto-runner-neutral (OpenSpec): `dewey gate distill-unattended` now checks the one file opencode-supervisor v2.9.1 actually reads for command-scoped profiles (jflowers/opencode-supervisor#51) — `opencode/supervisor/config.json` under an absolute `XDG_CONFIG_HOME`, else under `$HOME/.config` — and passes iff its strict-JSON `profiles` array holds a profile whose `match.command` (trimmed, leading `/` stripped) is `dewey-distill-auto`; absent file or no match refuses as `supervisor command profile unavailable`, unreadable / invalid JSON / non-array `profiles` refuses naming the file (the old `~/.config/opencode-supervisor/supervisor.yaml` probe refused on every machine). The verdict's `Notice:` line is gone. `/dewey-distill-auto` and the `distiller` agent drop the `#N` issue argument and the issue-comment step (stray arguments are ignored), and `gh issue comment` leaves the distiller's bash allowlist. The GitHub Actions trigger template (`workflow_templates.go`, `.github/workflows/dewey-distill.yml.example`) and its `dewey init` scaffolding are removed: scheduling is runner-neutral. Previously scaffolded examples in adopting repositories are not retired on re-init (no removal path in the tool-owned scaffold mechanism; follow-up). Modifies 018 FR-001/FR-004/FR-016/FR-022 and the #51 Assumption; removes FR-002/FR-003/SC-008.
- scaffold-bash-terminal-denies (OpenSpec, dewey #215): `dewey init` now ends every scaffolded agent `permission.bash` map with the seven terminal metacharacter denies (`*>*`, `*<*`, `*|*`, `*;*`, `*&*`, `*$(*`, `` *`* `` — each `deny`, placed last so they win over every allow under last-match-wins), closing the chaining, redirection, and command-substitution injection vector on every allowed prefix (the three allows — `dewey gate auto-answer`, `dewey gate distill-unattended`, `gh issue comment` — contain no shell metacharacters and stay runnable), matching the uf-scaffolded persona convention and unblocking the consumer re-scaffold PR unbound-force/unbound-force#1139 (whose instruction-lint preflight requires the last 7 `permission.bash` entries of every persona to be the terminal denies; dewey v3.6.0 scaffold output had to be hand-fixed and excluded there). The `` *`* `` key cannot appear in a raw string literal, so the templates splice it into the `agents.go` raw string literals via Go string concatenation (the `` `+ "`" +` `` technique `slash_commands.go` established), documented as the single backtick exception in the `deweyAgentDefinitions` doc comment. The tracked mirrors `.opencode/agents/curator.md` and `.opencode/agents/distiller.md` are regenerated with recomputed `dewey:scaffold` marker digests, and the `cli_test.go` shape guards are extended: the curator guard pins `permission.bash` as a nine-entry ordered list (`"*"` deny-all, the gate allow, the seven terminal denies), the distiller guard asserts the last-7-entry terminal-deny suffix (the consumer lint's last-7 semantics) plus `gh issue comment` allow preservation, and new doctored-fixture cases execute the rejection arms (a deleted terminal deny on both guards, an allow moved after the denies on the curator guard).
- tool-owned-scaffold-updates (OpenSpec, dewey #213): `dewey init` now splits tool-owned scaffolds (the nine `.opencode/commands/dewey-*.md` slash commands, the two `.opencode/agents/{curator,distiller}.md` agents, and `.github/workflows/dewey-distill.yml.example`) from user-owned files (`.uf/dewey/` config, `.opencode/dcp.jsonc`, `.gitignore` — write-once, `.gitignore` keeping its append-if-missing exception). Every tool-owned write ends with a final-line marker — `<!-- dewey:scaffold <version> sha256:<hex> -->` for markdown, `# dewey:scaffold <version> sha256:<hex>` for YAML — whose sha256 is a digest of the embedded canonical payload. On re-init, untouched-but-drifted marker files are refreshed to the embedded payload (logged `updated`), current ones untouched, customized files (marker digest mismatch, malformed marker, marker-less differing content, or symlinked path) preserved byte-for-byte (logged `skip (customized)`), missing files created (logged `scaffolded`), and a concurrent same-path create logs `skip (concurrent)`; pre-marker drifted files stay preserved until deleted and re-init'd. New `scaffold.go` in package main (`classifyScaffold` pure decision table, `scaffoldToolOwnedFiles` shared writer with sorted iteration and atomic temp-and-rename updates) applies one strict write discipline: slash-command and workflow-template write failures that previously succeeded silently now fail init naming the path (design R2 — read-only checkouts and CI now see hard errors). The repo's tracked scaffold copies gained the marker via the marker-bootstrap path.
- git-is-the-source-of-record-for-page-trust-tiers (OpenSpec, dewey #203): trust tiers for `compiled/` and `knowledge/` pages now derive from git at every index (new `gitref/` package — offline `<remote>/<default-branch>` ref resolution with flag-injection guards, one precedence chain: vault config → global config → `DEWEY_DEFAULT_BRANCH_REF` → git config `dewey.defaultBranchRef` → `origin/main`; plus batch default-branch blob mapping and pure-Go blob hashing). `validated` requires a canonical `tier: validated` frontmatter claim AND file-blob equality with the fetched ref; lowering (`tier: draft`, or `validity` in `stale-unverified`/`superseded`/`historical`) is honored from anywhere and outranks the grant; learnings clamp to `draft` on every route; a missing ref or non-git vault withholds the grant fail-safe (fixes #204 as a side effect — regenerated articles read as draft until merged). `promote` is now a frontmatter file edit on the current branch (transactional, path/symlink-validated, `compiled/`+`knowledge/` only) — the PR diff is the promotion artifact, the merge is the vouch, and the DB tier is a cache recomputed on the next index; two servers with the same fetched ref converge on the same tiers. The v1→v2 migration no longer resets compiled pages to draft (re-derivation happens at the next index); `PromotePagesTiers` removed from the store. This supersedes the content-bound store rule from demote-validated-on-regeneration (VTB-FR-001) — the git blob comparison is the authority, so `UpdatePage` applies no tier policy of its own and the caller-supplied tier always lands (GTS-FR-005). `dewey doctor` gained a Trust Tiers section (ref resolution with fix hints, differing files; `-v` lists them) and `dewey status`/`status --json` report the trust object. `vault.DeriveEffectiveTier` is the pure decision function; `vault.TierBlobResolver` is the optional nil-safe seam wired at every ingestion route (vault scan, source indexing, startup re-ingestion).
- gate-config-sources-parity (OpenSpec): `dewey gate auto-answer` now also checks the two config sources opencode-auto-question 0.3.0+ reads — `$AUTO_QUESTION_CONFIG` (used alone by the plugin) and `$OPENCODE_CONFIG_DIR/auto-question.jsonc` (merged over the global file) — so a `curator` or `*` entry in either no longer passes the gate. Candidate order is AUTO_QUESTION_CONFIG, home directory, OPENCODE_CONFIG_DIR, XDG (`resolveGateCandidates`, roles explicit/home/configDir/XDG, lexical de-duplication); every checked file is a refusal input, and files 2–4 stay checked when AUTO_QUESTION_CONFIG is set because the plugin's environment may differ from the gate's. Reported effective agents follow the plugin's merge rule (`effectiveGateAgents`: explicit file alone, else the config-dir file's `agents` over the home file's; XDG never). New fail-closed refusals: either variable relative after `~` expansion, and a missing AUTO_QUESTION_CONFIG file (the plugin treats it as an error). With neither variable set the candidate set and output are byte-identical and the existing gate suite passes unmodified; the advisory registration scan is unchanged.
- explicit-supersession-in-compile (OpenSpec, dewey #150): compile no longer resolves contradictions by recency — synthesis presents both positions with per-claim citations and proposes supersessions (`proposed_supersessions`/`dropped_proposals`) for human confirmation; compiled results carry per-article citation `coverage`; `store_compiled` validates declared `sources` against existing learnings (ES-FR-012) and returns the same proposal/coverage fields; new `supersede_learning` MCP tool applies confirmed pairs between two existing learnings with full-ladder validation and a bounded cycle walk; lint gained the `citation_coverage` kind over store-backed compiled articles (never auto-repaired); /dewey-distill's review gate asks which proposals to confirm alongside the promote selection and applies them via `supersede_learning` before promoting (curator allowlist extended to eight tools: the #152 six-tool baseline plus verify_candidates from #151 and supersede_learning from this change).
- gate-config-path-parity (OpenSpec, dewey #191): `dewey gate auto-answer` now evaluates every plugin config path the opencode-auto-question plugin could read, instead of a single XDG-first directory — the plugin's `src/config.ts` never consults `XDG_CONFIG_HOME`, so a divergent value made the gate verify a file the plugin never reads while the real config went unchecked (fail-open found in post-merge review of #187). The home-directory file `$HOME/.config/opencode/auto-question.jsonc` is always checked and authoritative for the effective agents list and default-applied flag (the plugin reads only that path), plus `$XDG_CONFIG_HOME/opencode/auto-question.jsonc` when `XDG_CONFIG_HOME` is a non-empty absolute path other than `$HOME/.config` (symlink evaluation deliberately avoided — aliasing can only over-check, never under-check). Every checked file is a refusal input: a `curator` or `*` entry or an unverifiable file at any checked path refuses, first offender in fixed home-then-XDG order, and no clean file masks an offending one; the verdict names every checked path through `Also checked:` lines on pass and refusal (`gateVerdict.AdditionalConfigFiles`, sanitized via `safeValue`). Fail-closed tightened: an unset, empty, or relative `$HOME` refuses even when `XDG_CONFIG_HOME` is set (the plugin's Node `homedir()` passwd fallback is unobservable to the gate). Single-path output stays byte-identical when `XDG_CONFIG_HOME` is unset, empty, or coincides — the existing gate suite passes unmodified; per-file evaluation extracted into `evaluateGateCandidate` wrapping `resolvePluginAgents`; the advisory registration scan keeps its single directory.
- dewey-distill-verify-step (OpenSpec, dewey #151): Added the read-only `verify_candidates` MCP tool (`tools/verify.go` — draft-candidate enumeration across `learning/`, `compiled/`, and `knowledge/` with pages/tags selectors, anchor verification reusing `learningAnchors` and the `anchorChecker` seam, compiled-article source aggregation with per-source results alongside the aggregate, fixed result enum with `checked`/`skipped`/`failed` pass status and error routing so a failed pass is never presented as verified, deterministic ordering, per-call timeout and pass budget) and a verify step in `/dewey-distill` between compile/curate and the review gate presenting each candidate's evidence locators and verification result before the human promotion choice; nothing is auto-promoted. The curator allowlist gains exactly `verify_candidates` in both the frontmatter `tools:` map and the prompt-text allowlist (human-authorized at the 2026-11-11 spec-review pause, recorded in the change's proposal.md; tracked `.opencode/agents/curator.md` and the `agents.go` scaffold mirror stay byte-identical). Registered in the store-backed read-write block after `promote`. Website: website#371.
- curator-tool-allowlist (OpenSpec, dewey #192): The curator's six-tool Dewey MCP allowlist (`lint`, `list_pages`, `compile`, `curate`, `store_compiled`, `promote`) is now enforced by the agent frontmatter `tools:` map rather than prompt text alone — a deny-all-then-allow-six shape: `"dewey_*": false` denies every Dewey tool ahead of the six `true` allows that re-enable exactly the allowlist, and `"replicator_*": false` denies every other MCP server configured in the repository-root `opencode.json` (the shape test derives that server set fail-closed, so a configured server missing a deny entry fails the test). The tracked `.opencode/agents/curator.md` is mirrored byte-identically in the embedded `deweyAgentDefinitions["curator.md"]` copy in `agents.go` that `dewey init` scaffolds, and `cli_test.go` guards both copies: `TestCuratorAgent_FrontmatterToolAllowlist` asserts the frontmatter shape and deny-before-allow ordering, and `TestCuratorAgent_AllowlistParity` holds the frontmatter allow set and the prompt-text allowlist to set equality so the two lists cannot drift apart in either direction. The tool glob keys assume the `dewey` MCP server key from `opencode.json`; a repo configuring the server under a different key must adjust the globs. Website: docs website#371, tutorial website#376, blog website#377 (each extended by comment — the frontmatter enforcement supersedes the prompt-only boundary those issues describe).
- curator-agent-human-gates (OpenSpec, dewey #152): Added a least-privilege `curator` agent (`.opencode/agents/curator.md`, scaffolded by `dewey init` when `.opencode/` exists, tracked/shipped byte-identical via `agents.go`), bound `/dewey-distill` to it via `agent:` frontmatter, and made its gates human-only. Its tool boundary is frontmatter-enforced, not prompt-only (curator-tool-allowlist): the agent's `tools:` map carries `"dewey_*": false` followed by `true` allows for exactly the six allowlisted Dewey tools (`lint`, `list_pages`, `compile`, `curate`, `store_compiled`, `promote`) and `"replicator_*": false` for the other MCP servers configured in the repository-root `opencode.json`, mirrored byte-identically in the embedded `deweyAgentDefinitions["curator.md"]` copy in `agents.go` and guarded by shape and parity tests in `cli_test.go` (`TestCuratorAgent_FrontmatterToolAllowlist`, `TestCuratorAgent_AllowlistParity`). New `dewey gate auto-answer` subcommand (`gate.go`) deterministically resolves the opencode-auto-question plugin config (JSONC with full-entry `{env:VAR}` interpolation, trim + case-fold normalization, documented default `["autonomy"]`), scans plugin registration as advisory context, and fails closed on unreadable/unparseable/unresolvable config or a missing curator definition; both gate questions carry the `HUMAN_GATE:` marker. No guard relaxation is committed to the repo — any curator supervisor override lives in the user's global config. Website: docs website#371, tutorial website#376, blog website#377.
- read-tools-bare-names (OpenSpec): `get_page` and every name-based read through the vault client (including `get_links` forward direction, `traverse` start pages, `get_whiteboard`, `bulk_update_properties`, and `journal_range` — illustrative, since the seam is every `GetPage`/`GetPageBlocksTree` caller) now resolve bare names on the store fallback — exact match, then `compiled/<name>`, then `learning/<name>`, first match wins; vault files keep precedence, slash-bearing names skip the shorthand, and the write guard plus `promote` stay exact/strict. Per-probe store lookups are wrapped with the key they attempted (dewey #140)
- serialize-supersession-writes (OpenSpec, dewey #166): concurrent same-target supersessions in `store_learning` are serialized at write time — a compare-and-swap store claim (`Store.ClaimSupersession`, guarded on the target recording no `superseded_by`) plus a file leg that re-reads the markdown backup and refuses to overwrite a differing recorded successor, so exactly one successor is recorded; a losing call keeps its learning with its `supersedes` claim and returns `supersedes_warning` naming the winner; supersession and lint's anchor fix share one `withLearningPropsLock` hold across both legs; the winning chain survives `graph.db` loss through re-ingestion.
- lint-anchor-drift (OpenSpec, dewey #147 / PR #159): `lint` gained `anchor_missing` and `anchor_drift` checks for learnings whose `as_of` pins the vault's own repository, comparing each `<repo>:<path>` evidence locator at the pin and `HEAD` via local git (`tools/lint_anchors.go`, `anchorChecker` interface; 5s per call, 60s per pass, request context; `--no-ext-diff --no-textconv`). Every result carries `anchor_checks` (`checked`/`skipped`/`failed` + `reason`). `fix` marks drifted learnings `validity: stale-unverified` in store and backup, never tiers; `fixed.anchor_drift` counts store writes and `anchor_fix_warnings` lists backup failures. Backup writes and property decoding are shared with #146 supersession (`updateLearningBackup`, `decodeLearningProperties`). Website: docs website#398, blog website#399.
- search-compound-terms (OpenSpec): In-memory search index now indexes hyphenated and snake_case compound terms whole AND by component (≥2 bytes, matching the tokenize term-length convention); queries return exact-term matches first, then fill remaining slots up to the limit with blocks matching every component; the FullTextSearch store merge is gated on the exact-match count so store-only pages holding a full compound ID rank ahead of component-only fills (resolves #149, part of #153)
- learning-temporal-validity (OpenSpec, dewey #146 / PR #156): `store_learning` gained temporal-validity metadata — automatic `as_of` git pin (`<repo>@<HEAD sha>`, injectable via `WithAsOfResolver`), optional `evidence` (≤50 locators, 512 runes each), `validity` (`current`/`stale-unverified`/`superseded`/`historical`, absent = unknown), and two-way `supersedes`/`superseded_by` links (append-only, `supersedes_warning` on partial back-link failure); new `tools/learning_temporal.go` pure helpers; all validation runs before any write; fields round-trip through re-ingestion; no SQL schema change (fields live in `properties` JSON)
- 017-openai-compatible-providers: Added `openaicompat/` shared transport, `OpenAICompatibleEmbedder`, `OpenAICompatibleSynthesizer`, environment-only API-key chain (`DEWEY_EMBEDDING_API_KEY` / `DEWEY_SYNTHESIS_API_KEY` → `DEWEY_API_KEY` → `OPENROUTER_API_KEY` on the exact `openrouter.ai` host), 429 retry parity with Vertex, cached `/models` probe, provider-aware doctor/startup/index warnings, and `UnavailableReasoner` capability interfaces on both providers
- dewey-distill (OpenSpec): Added the `openai-compatible` synthesis provider (`synthesis.api_key`/`DEWEY_SYNTHESIS_API_KEY`, configurable timeout and max tokens, 429 retry, truncation detection), server-side `compile`/`curate` wiring via `WithSynthesizer`, shared index mutex for compile, validated-article retention through compiles plus `store_compiled` validated-overwrite refusal, batch `promote` with a tools-side resolution ladder (`resolvePromotePage`) over index-backed store queries backed by schema v3 NOCASE indexes (subsumes #91), `/dewey-distill` slash command, and doctor diagnostics for the new provider
- mcp-internal-store-access (OpenSpec): MCP read tools (get_page, get_page_blocks_tree, get_block, list_pages, search, find_by_tag) now serve a unified live view of vault files and persistent store pages via vault read bridge (RLock snapshot → live store read-through, vault precedence, no caching); promote resolves bare names against compiled/ then learning/ and distinguishes lookup errors from absence; CLI promote reports lock-holder PID/command; shared persistent-storage error with lock hint across tools (dewey #90, #91)
- dewey-publish (OpenSpec): Added `artifacts` package (plan/sync sweep of `.uf/dewey/{learnings,compiled,knowledge}` from working tree, stashes, unpushed commits; credential screening; bounded gitignore fix), `dewey artifacts plan|sync` CLI commands, `/dewey-publish` slash command (non-destructive, mandatory human approval gate)
- 016-pluggable-providers: Added Vertex AI embedding and synthesis providers, `store_compiled` MCP tool, global config fallback (`~/.config/dewey/config.yaml`), factory functions `embed.NewEmbedderFromConfig()` and `llm.NewSynthesizerFromConfig()`, `golang.org/x/oauth2/google` dependency
- learning-identity-collision-fix (OpenSpec): Changed learning identity format from `{tag}-{sequence}` to `{tag}-{YYYYMMDDTHHMMSS}-{author}` with three-tier author resolution (`DEWEY_AUTHOR` env var → `git config user.name` → `"anonymous"`), sub-second collision avoidance via `O_CREATE|O_EXCL` with suffix fallback, removed `NextLearningSequence` from store, backward-compatible re-ingestion of old-format files
- 015-curated-knowledge-stores: Added `curate/` package (config parsing + curation pipeline), `dewey curate` CLI command, `curate` MCP tool, file-backed learnings (`.uf/dewey/learnings/`), `curated` trust tier, knowledge stores (`.uf/dewey/knowledge-stores.yaml`), background curation goroutine, lint knowledge store quality metrics
- 012-background-index: Added Go 1.25 (per `go.mod`) + `sync/atomic` (readiness flag), `sync` (shared mutex)
- 002-quality-ratchets: Added Go 1.25 (per `go.mod`)
- 001-core-implementation: Added Go 1.25 (per `go.mod`) + `modernc.org/sqlite` v1.47.0 (pure-Go SQLite), `github.com/k3a/html2text` v1.4.0 (HTML-to-text for web crawl), `github.com/modelcontextprotocol/go-sdk` v1.2.0 (existing MCP SDK), `github.com/spf13/cobra` (CLI framework), `github.com/charmbracelet/log` (structured logging)

- 001-core-implementation: Added Go 1.25 (per `go.mod`) + `modernc.org/sqlite` v1.47.0 (pure-Go SQLite), `github.com/k3a/html2text` v1.4.0 (HTML-to-text for web crawl), `github.com/modelcontextprotocol/go-sdk` v1.2.0 (existing MCP SDK)

<!-- MANUAL ADDITIONS START -->
<!-- MANUAL ADDITIONS END -->
<!-- scaffolded by unbound vdev -->
<!-- scaffolded by unbound vdev -->

## Convention Packs

This repository uses convention packs scaffolded by
unbound-force. Agents MUST read the applicable pack(s)
before writing or reviewing code.

- `.opencode/uf/packs/default.md`
- `.opencode/uf/packs/default-custom.md`
- `.opencode/uf/packs/severity.md`
- `.opencode/uf/packs/content.md`
- `.opencode/uf/packs/content-custom.md`
- `.opencode/uf/packs/go.md`
- `.opencode/uf/packs/go-custom.md`
