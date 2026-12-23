import { execSync } from "node:child_process"
import {
  readFileSync,
  writeFileSync,
  mkdtempSync,
  rmSync,
  existsSync,
} from "node:fs"
import { resolve, join } from "node:path"
import { tmpdir } from "node:os"
import { tool, type PluginModule } from "@opencode-ai/plugin"
import { classifyBranch } from "../../lib/branch-classification.js"
import { z } from "zod"
import {
  defaultGitExec,
  failure,
  normalizeModelName,
  sanitizeSlug,
  success,
  type GitExec,
} from "../../lib/uf-workflow-types.js"

// Re-export envelope helpers and shared utilities for consumer convenience.
export { defaultGitExec, failure, normalizeModelName, sanitizeSlug, success } from "../../lib/uf-workflow-types.js"
export type { GitExec, ToolFailure, ToolResult, ToolSuccess } from "../../lib/uf-workflow-types.js"

// ---------------------------------------------------------------------------
// Secret detection patterns
// ---------------------------------------------------------------------------

/** Filename patterns that indicate potential secret material. */
const SECRET_PATTERNS = [
  /^\.env$/,
  /^\.env\..+$/,
  /\.pem$/,
  /\.key$/,
  /^id_rsa/,
  /\.p12$/,
  /\.pfx$/,
  /\.jks$/,
  /\.keystore$/,
  /^credentials\.json$/,
  /^secrets\.json$/,
]

/** Test whether a filename matches any secret pattern. */
function isSecretCandidate(filename: string): boolean {
  const base = filename.split("/").pop() ?? filename
  return SECRET_PATTERNS.some((p) => p.test(base))
}

// ---------------------------------------------------------------------------
// Rev-list count parsing
// ---------------------------------------------------------------------------

/**
 * Parse `git rev-list --count` output as a finite non-negative
 * integer.
 *
 * The trimmed output must be entirely digits — git emits only
 * digits and a newline on success — so partially numeric output
 * ("2x") is rejected rather than prefix-parsed by parseInt.
 * Unparseable-but-successful output (empty, garbage, or partially
 * numeric) throws so callers route it through their
 * count-failure envelope — the `parseInt(x, 10) || 0` coercion
 * this replaces silently produced the 0 sentinel, making
 * "genuinely zero" indistinguishable from "failed to count" and
 * suppressing the gate the counts decide.
 *
 * @param output - Raw stdout of a `git rev-list --count` command.
 * @returns The parsed commit count.
 * @throws When the trimmed output is not entirely digits or does
 *   not parse as a finite integer.
 */
function parseRevCount(output: string): number {
  // parseInt is prefix-tolerant ("2x" parses as 2), so the full
  // trimmed token must be digits before parseInt runs; the
  // finiteness check stays as defense-in-depth for digit strings
  // long enough to overflow to Infinity.
  const trimmed = output.trim()
  const count = /^\d+$/.test(trimmed) ? parseInt(trimmed, 10) : NaN
  if (!Number.isFinite(count)) {
    throw new Error(
      `unparseable rev-list --count output: ${JSON.stringify(trimmed)}`,
    )
  }
  return count
}

// ---------------------------------------------------------------------------
// GitHub remote-URL slug parsing (uf_finale_pr_context fork detection;
// fix-finale-fork-detection design.md D1-D3)
// ---------------------------------------------------------------------------

/** Length bound for a resolved remote URL, applied after trimming (D1). */
const REMOTE_URL_MAX_LENGTH = 2048

/**
 * Control characters (C0 controls and DEL, null bytes included) never
 * appear in a legitimate git remote URL body; their presence marks the
 * value as unparseable so it takes the no-argument fallback (D1).
 */
const REMOTE_URL_CONTROL_PATTERN = /[\x00-\x1f\x7f]/

/**
 * GitHub owner allow-list (D3): alphanumeric start, single interior
 * hyphens, at most 39 characters. A segment failing this pattern never
 * reaches a gh command string.
 */
const GITHUB_OWNER_PATTERN = /^[A-Za-z0-9](?:[A-Za-z0-9]|-(?=[A-Za-z0-9])){0,38}$/

/**
 * GitHub repository-name allow-list (D3): alphanumeric start, then
 * alphanumerics, `.`, `_`, `-`.
 */
const GITHUB_REPO_NAME_PATTERN = /^[A-Za-z0-9][A-Za-z0-9._-]*$/

/** Validated `owner/name` pair parsed from a GitHub remote URL. */
interface GithubRepoSlug {
  readonly owner: string
  readonly name: string
}

/** Parsed `gh repo view --json isFork,parent` result (D2). */
interface GhRepoViewResult {
  readonly isFork: boolean
  readonly forkParent: { owner: string; repo: string } | null
}

/**
 * Validate an owner/name pair against the GitHub segment allow-lists
 * (D3) before either segment reaches a gh command string. The same
 * allow-lists gate the slug parsed from the remote URL and the parent
 * fields taken from the gh response (defense in depth at the second
 * trust boundary).
 *
 * @param owner - Repository owner (user or organization) segment.
 * @param name - Repository name segment.
 * @returns True when both segments pass their allow-lists.
 */
function isValidGithubRepoSlug(owner: string, name: string): boolean {
  return (
    GITHUB_OWNER_PATTERN.test(owner) && GITHUB_REPO_NAME_PATTERN.test(name)
  )
}

/**
 * Parse a validated `owner/name` slug from origin's resolved push URL
 * (D1-D3).
 *
 * The URL is external, potentially credential-bearing input, so
 * hygiene runs before parsing: surrounding whitespace and newlines are
 * trimmed, values over 2048 characters or containing control
 * characters (including null bytes) are unparseable, and any userinfo
 * component of a scheme URL (`scheme://user:password@host/...`) is
 * discarded before the host and path are examined — only the host and
 * path feed the slug, so credentials can never reach the slug, a
 * command string, a log, or an artifact. Accepted forms (trailing
 * `.git` or `/` ignored):
 *
 * - `git@github.com:owner/name.git` (scp-like SSH)
 * - `ssh://git@github.com/owner/name.git`
 * - `https://github.com/owner/name.git`
 *
 * Both segments must then pass the D3 allow-lists. Anything else — a
 * non-GitHub host, a hostile value, a failed validation — returns null
 * so the caller falls back to gh's no-argument default resolution
 * (D4).
 *
 * @param remoteUrl - Raw output of `git remote get-url --push origin`.
 * @returns The validated slug, or null when the URL is unparseable.
 */
function parseGithubRepoSlug(remoteUrl: string): GithubRepoSlug | null {
  const url = remoteUrl.trim()
  if (url.length === 0 || url.length > REMOTE_URL_MAX_LENGTH) {
    return null
  }
  if (REMOTE_URL_CONTROL_PATTERN.test(url)) {
    return null
  }
  // Scheme forms: https://[user:password@]github.com[:port]/owner/name
  // and ssh://[user:password@]github.com[:port]/owner/name. The
  // userinfo group matches and is discarded in the same step, before
  // the host and path are examined (D1).
  const schemeMatch =
    /^(?:https|ssh):\/\/(?:[^@/]*@)?github\.com(?::\d+)?\/(.+)$/.exec(url)
  // scp-like form: [user@]github.com:owner/name — no scheme, no port.
  const scpMatch = /^(?:[^@/]+@)?github\.com:(.+)$/.exec(url)
  const rawPath = schemeMatch?.[1] ?? scpMatch?.[1]
  if (rawPath === undefined) {
    return null
  }
  // Strip a trailing `/` first, then a trailing `.git`, so `name.git/`
  // reduces to `name`; stripping in the other order would leave
  // `name.git`, which the name allow-list accepts because dots are
  // legal in repository names.
  const cleanedPath = rawPath.replace(/\/$/, "").replace(/\.git$/, "")
  const pathMatch = /^([^/]+)\/([^/]+)$/.exec(cleanedPath)
  if (pathMatch === null) {
    return null
  }
  const owner = pathMatch[1]
  const name = pathMatch[2]
  if (!isValidGithubRepoSlug(owner, name)) {
    return null
  }
  return { owner, name }
}

/**
 * Parse and validate the output of `gh repo view --json isFork,parent`
 * (D2-D4).
 *
 * The JSON is external input feeding PR targeting, so the fields are
 * narrowed at runtime instead of asserted: the output must be a JSON
 * object whose `isFork` is a boolean, and when `isFork` is true,
 * `parent.owner.login` and `parent.name` must be strings passing the
 * same D3 allow-lists as the local slug. Invalid JSON, a missing or
 * mistyped `isFork`, or `isFork: true` with a null or malformed
 * parent returns null and the caller keeps its fail-soft defaults.
 *
 * @param output - Trimmed stdout of the gh repo view command.
 * @returns The derived isFork/forkParent pair, or null on malformed
 *   output.
 */
function parseGhRepoViewOutput(output: string): GhRepoViewResult | null {
  let parsed: unknown
  try {
    parsed = JSON.parse(output)
  } catch {
    return null
  }
  if (typeof parsed !== "object" || parsed === null) {
    return null
  }
  const root = parsed as Record<string, unknown>
  if (typeof root.isFork !== "boolean") {
    return null
  }
  if (!root.isFork) {
    return { isFork: false, forkParent: null }
  }
  const parent = root.parent
  if (typeof parent !== "object" || parent === null) {
    return null
  }
  const parentObj = parent as Record<string, unknown>
  const parentOwner = parentObj.owner
  if (typeof parentOwner !== "object" || parentOwner === null) {
    return null
  }
  const login = (parentOwner as Record<string, unknown>).login
  const name = parentObj.name
  if (typeof login !== "string" || typeof name !== "string") {
    return null
  }
  if (!isValidGithubRepoSlug(login, name)) {
    return null
  }
  return { isFork: true, forkParent: { owner: login, repo: name } }
}

// ---------------------------------------------------------------------------
// 1. uf_finale_startup — Branch safety and working tree context
// ---------------------------------------------------------------------------

/**
 * Factory for the uf_finale_startup tool.
 *
 * @param exec - Injectable git executor for command execution.
 * @param cwd - Working directory for git operations.
 * @returns The uf_finale_startup tool.
 */
export function createUfFinaleStartupTool(
  exec: GitExec,
  cwd: string,
): ReturnType<typeof tool> {
  return tool({
    description:
      "Gather branch safety and working tree context for the finale " +
      "workflow. Returns branch name, type, uncommitted changes, " +
      "secret candidates, and unpushed commits.",
    execute: async () => {
      try {
        const branch = exec(["rev-parse", "--abbrev-ref", "HEAD"], cwd)
        // Delegates to the shared pure classifier (lib/branch-classification)
        // so the branch gate and this tool cannot drift apart (DRY; OpenSpec
        // change unleash-deterministic-tools). The output contract is
        // unchanged, including main/master -> branchType "other" + isMain.
        const { branchType, changeName, isMain } = classifyBranch(branch)

        // Check for uncommitted changes.
        let porcelainOutput = ""
        try {
          porcelainOutput = exec(["status", "--porcelain"], cwd)
        } catch {
          // Empty status is fine.
        }
        const hasChanges = porcelainOutput.length > 0

        // Scan changed files for secret candidates.
        const secretCandidates: string[] = []
        if (porcelainOutput) {
          const lines = porcelainOutput.split("\n").filter((l) => l.length > 0)
          for (const line of lines) {
            // git status --porcelain format: XY filename (or XY filename -> renamed)
            const filename = line.slice(3).split(" -> ").pop()?.trim() ?? ""
            if (filename && isSecretCandidate(filename)) {
              secretCandidates.push(filename)
            }
          }
        }

        // Unpushed commits (empty if no upstream).
        const unpushedCommits: Array<{ sha: string; subject: string }> = []
        try {
          const logOutput = exec(["log", "@{u}..HEAD", "--oneline"], cwd)
          if (logOutput) {
            const lines = logOutput.split("\n").filter((l) => l.length > 0)
            for (const line of lines) {
              const spaceIdx = line.indexOf(" ")
              if (spaceIdx > 0) {
                unpushedCommits.push({
                  sha: line.slice(0, spaceIdx),
                  subject: line.slice(spaceIdx + 1),
                })
              }
            }
          }
        } catch {
          // No upstream tracking — unpushedCommits stays empty.
        }

        const data = {
          branch,
          isMain,
          branchType,
          changeName,
          hasChanges,
          secretCandidates,
          unpushedCommits,
        }

        return { output: JSON.stringify(success(data)) }
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : String(err)
        return {
          output: JSON.stringify(
            failure(msg, { retryable: false, code: "STARTUP_ERROR" }),
          ),
        }
      }
    },
  })
}

// ---------------------------------------------------------------------------
// 2. uf_finale_stage — Stage all changes except Dewey learnings
// ---------------------------------------------------------------------------

/**
 * Dewey learnings never ride a feature branch: they reach the default
 * branch through a separate learnings PR (AGENTS.md Commit scope).
 */
const LEARNINGS_DIR = ".uf/dewey/learnings"

/**
 * Factory for the uf_finale_stage tool.
 *
 * @param exec - Injectable git executor for command execution.
 * @param cwd - Working directory for git operations.
 * @returns The uf_finale_stage tool.
 */
export function createUfFinaleStageTool(
  exec: GitExec,
  cwd: string,
): ReturnType<typeof tool> {
  return tool({
    description:
      "Stage all changes in the working tree except .uf/dewey/learnings/ " +
      "and return the count of staged files. Learnings stay untracked for " +
      "the separate learnings PR.",
    execute: async () => {
      try {
        exec(["add", "--", ".", `:(exclude)${LEARNINGS_DIR}`], cwd)
        exec(["reset", "-q", "--", LEARNINGS_DIR], cwd)
        const stagedOutput = exec(["diff", "--cached", "--name-only"], cwd)
        const files = stagedOutput
          .split("\n")
          .filter((f) => f.length > 0)
        return {
          output: JSON.stringify(
            success({ fileCount: files.length, files }),
          ),
        }
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : String(err)
        return {
          output: JSON.stringify(
            failure(msg, { retryable: false, code: "STAGE_ERROR" }),
          ),
        }
      }
    },
  })
}

// ---------------------------------------------------------------------------
// 3. uf_finale_commit_context — Diff stat, recent log, normalized model
// ---------------------------------------------------------------------------

/**
 * Factory for the uf_finale_commit_context tool.
 *
 * @param exec - Injectable git executor for command execution.
 * @param cwd - Working directory for git operations.
 * @returns The uf_finale_commit_context tool.
 */
export function createUfFinaleCommitContextTool(
  exec: GitExec,
  cwd: string,
): ReturnType<typeof tool> {
  return tool({
    description:
      "Gather commit context: cached diff stat, recent log, and " +
      "normalized model name for commit message authorship.",
    args: {
      rawModelId: z.string().describe(
        "Raw model identifier to normalize " +
          "(e.g. google-vertex-anthropic/claude-sonnet-4-20250514@default)",
      ),
    },
    execute: async (args: { rawModelId: string }) => {
      // Inner operations have their own error handling;
      // normalizeModelName is pure and cannot throw.
      let diffStat = ""
      try {
        diffStat = exec(["diff", "--cached", "--stat"], cwd)
      } catch {
        // No cached diff is possible.
      }

      let recentLog = ""
      try {
        recentLog = exec(["log", "-5", "--oneline"], cwd)
      } catch {
        // New repo with no commits.
      }

      const normalizedModel = normalizeModelName(args.rawModelId)

      return {
        output: JSON.stringify(
          success({ diffStat, recentLog, normalizedModel }),
        ),
      }
    },
  })
}

// ---------------------------------------------------------------------------
// 4. uf_finale_base_state — PR base remote, branch, and ahead/behind counts
// ---------------------------------------------------------------------------

/**
 * Factory for the uf_finale_base_state tool.
 *
 * @param exec - Injectable git executor for command execution.
 * @param cwd - Working directory for git operations.
 * @returns The uf_finale_base_state tool.
 */
export function createUfFinaleBaseStateTool(
  exec: GitExec,
  cwd: string,
): ReturnType<typeof tool> {
  return tool({
    description:
      "Resolve the PR base remote (upstream when configured, else origin) " +
      "and base branch (remote HEAD symbolic ref, main fallback), fetch " +
      "the base, and report how far HEAD is ahead of and behind the base.",
    execute: async () => {
      try {
        // Remote resolution: upstream preferred when listed, else origin.
        const remotes = exec(["remote"], cwd)
          .split("\n")
          .map((r) => r.trim())
          .filter((r) => r.length > 0)
        const remote = remotes.includes("upstream") ? "upstream" : "origin"

        // Base branch resolution: remote HEAD symbolic ref, main fallback.
        let baseBranch = "main"
        try {
          const symref = exec(
            ["symbolic-ref", `refs/remotes/${remote}/HEAD`],
            cwd,
          ).trim()
          const prefix = `refs/remotes/${remote}/`
          if (symref.startsWith(prefix) && symref.length > prefix.length) {
            baseBranch = symref.slice(prefix.length)
          }
        } catch {
          // Symbolic ref unset — the main fallback stands.
        }

        const baseRef = `${remote}/${baseBranch}`

        // Fetch the base branch — the tool's only side effect.
        try {
          exec(["fetch", remote, baseBranch], cwd)
        } catch (fetchErr: unknown) {
          const msg =
            fetchErr instanceof Error ? fetchErr.message : String(fetchErr)
          return {
            output: JSON.stringify(
              failure(`Could not fetch ${remote} ${baseBranch}: ${msg}`, {
                retryable: true,
                code: "BASE_SYNC_FETCH",
              }),
            ),
          }
        }

        // Ahead/behind counts versus the fetched base ref. Count
        // failures — exec throws and unparseable output alike —
        // route through a retryable failure envelope: behindBy
        // decides the step-4 sync gate and MUST NOT silently
        // read as 0.
        let aheadBy = 0
        let behindBy = 0
        try {
          const ahead = exec(["rev-list", `${baseRef}..HEAD`, "--count"], cwd)
          aheadBy = parseRevCount(ahead)
          const behind = exec(["rev-list", `HEAD..${baseRef}`, "--count"], cwd)
          behindBy = parseRevCount(behind)
        } catch (countErr: unknown) {
          const msg =
            countErr instanceof Error ? countErr.message : String(countErr)
          return {
            output: JSON.stringify(
              failure(`Could not count commits versus ${baseRef}: ${msg}`, {
                retryable: true,
                code: "BASE_SYNC_COUNT",
              }),
            ),
          }
        }

        const data = { remote, baseBranch, baseRef, aheadBy, behindBy }

        return { output: JSON.stringify(success(data)) }
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : String(err)
        return {
          output: JSON.stringify(
            failure(msg, { retryable: false, code: "BASE_STATE_ERROR" }),
          ),
        }
      }
    },
  })
}

// ---------------------------------------------------------------------------
// 5. uf_finale_push_state — Upstream and divergence info
// ---------------------------------------------------------------------------

/**
 * Factory for the uf_finale_push_state tool.
 *
 * @param exec - Injectable git executor for command execution.
 * @param cwd - Working directory for git operations.
 * @returns The uf_finale_push_state tool.
 */
export function createUfFinalePushStateTool(
  exec: GitExec,
  cwd: string,
): ReturnType<typeof tool> {
  return tool({
    description:
      "Check push state: whether an upstream exists, and if so, how " +
      "many commits ahead/behind and whether the branches have diverged.",
    execute: async () => {
      try {
        let upstreamExists = false
        try {
          exec(["rev-parse", "--abbrev-ref", "@{u}"], cwd)
          upstreamExists = true
        } catch {
          // No upstream tracking configured.
        }

        // Ahead/behind counts versus the tracking upstream. Count
        // failures — exec throws and unparseable output alike —
        // route through a retryable failure envelope, mirroring
        // the sibling uf_finale_base_state BASE_SYNC_COUNT fix:
        // diverged decides the step-5 push gate's divergence
        // warning and MUST NOT silently read as false through
        // swallowed zero counts.
        let aheadBy = 0
        let behindBy = 0
        let diverged = false

        if (upstreamExists) {
          try {
            const ahead = exec(["rev-list", "@{u}..HEAD", "--count"], cwd)
            aheadBy = parseRevCount(ahead)
            const behind = exec(["rev-list", "HEAD..@{u}", "--count"], cwd)
            behindBy = parseRevCount(behind)
          } catch (countErr: unknown) {
            const msg =
              countErr instanceof Error ? countErr.message : String(countErr)
            return {
              output: JSON.stringify(
                failure(`Could not count commits versus @{u}: ${msg}`, {
                  retryable: true,
                  code: "PUSH_SYNC_COUNT",
                }),
              ),
            }
          }
          diverged = aheadBy > 0 && behindBy > 0
        }

        const data = { upstreamExists, diverged, aheadBy, behindBy }

        return { output: JSON.stringify(success(data)) }
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : String(err)
        return {
          output: JSON.stringify(
            failure(msg, { retryable: false, code: "PUSH_STATE_ERROR" }),
          ),
        }
      }
    },
  })
}

// ---------------------------------------------------------------------------
// 6. uf_finale_pr_context — PR metadata, fork info, templates, issue link
// ---------------------------------------------------------------------------

/**
 * Factory for the uf_finale_pr_context tool.
 *
 * @param exec - Injectable git executor for command execution.
 * @param cwd - Working directory for git operations.
 * @returns The uf_finale_pr_context tool.
 */
export function createUfFinalePrContextTool(
  exec: GitExec,
  cwd: string,
): ReturnType<typeof tool> {
  return tool({
    description:
      "Gather PR context: existing PR, fork status, PR template sections, " +
      "commit log, diff stat, originating issue (tier-routing route " +
      "decision or .openspec.yaml), and unleash summary.",
    execute: async () => {
      try {
        // Existing PR — uses gh CLI directly (not GitExec).
        let existingPr: { number: number; url: string; title: string } | null =
          null
        try {
          const prJson = execSync(
            "gh pr view --json number,url,title",
            { cwd, encoding: "utf-8", stdio: ["pipe", "pipe", "pipe"] },
          ).trim()
          const parsed = JSON.parse(prJson) as {
            number: number
            url: string
            title: string
          }
          existingPr = {
            number: parsed.number,
            url: parsed.url,
            title: parsed.title,
          }
        } catch {
          // No existing PR or gh not available.
        }

        // Fork detection — push-remote-first (fix-finale-fork-detection
        // design.md D1-D4). isFork answers "is the repository this
        // branch pushes to a fork?", but gh's no-argument default
        // resolution prefers an `upstream` remote, so a fork checkout
        // with upstream answered about the parent and reported
        // isFork: false (#1583).
        let isFork = false
        let forkParent: { owner: string; repo: string } | null = null
        try {
          // D1: resolve origin's effective push URL through the
          // injected GitExec — the repository `git push origin`
          // reaches. The raw URL is credential-bearing external input:
          // it is never written to a log, artifact, or error message,
          // and a git failure (no origin remote) just yields no slug.
          let slug: GithubRepoSlug | null = null
          try {
            const remoteUrl = exec(
              ["remote", "get-url", "--push", "origin"],
              cwd,
            )
            slug = parseGithubRepoSlug(remoteUrl)
          } catch {
            // No origin remote (or git unavailable) — D4 fallback.
          }

          // D2/D3: exactly one combined gh call per invocation. The
          // slug passed the D3 allow-lists before this interpolation;
          // anything else takes the no-argument form with gh's own
          // default resolution.
          const repoViewCommand =
            slug === null
              ? "gh repo view --json isFork,parent"
              : `gh repo view ${slug.owner}/${slug.name} --json isFork,parent`
          const repoJson = execSync(repoViewCommand, {
            cwd,
            encoding: "utf-8",
            stdio: ["pipe", "pipe", "pipe"],
          }).trim()

          // D4: derive the fields. Malformed output (invalid JSON, a
          // missing or mistyped isFork, isFork: true with a null or
          // malformed parent) leaves the fail-soft defaults in place.
          const repoView = parseGhRepoViewOutput(repoJson)
          if (repoView !== null) {
            isFork = repoView.isFork
            forkParent = repoView.forkParent
          }
        } catch {
          // gh not available or the call failed — assume not a fork.
        }

        // PR template sections.
        const templateSections: string[] = []
        const templatePath = resolve(
          cwd,
          ".github/PULL_REQUEST_TEMPLATE.md",
        )
        try {
          const templateContent = readFileSync(templatePath, "utf-8")
          const headingRegex = /^## (.+)$/gm
          let match: RegExpExecArray | null
          while ((match = headingRegex.exec(templateContent)) !== null) {
            templateSections.push(match[1].trim())
          }
        } catch {
          // No template file — sections stay empty.
        }

        // Commit log between merge-base and HEAD.
        const commitLog: Array<{ sha: string; subject: string }> = []
        let diffStat = ""
        try {
          const mergeBase = exec(
            ["merge-base", "HEAD", "origin/main"],
            cwd,
          )
          // SHA validation — defense-in-depth against poisoned output.
          if (!/^[0-9a-f]{40}$/.test(mergeBase.trim())) {
            throw new Error("Invalid merge-base SHA")
          }
          const logOutput = exec(
            ["log", "--oneline", `${mergeBase}..HEAD`],
            cwd,
          )
          if (logOutput) {
            for (const line of logOutput.split("\n").filter((l) => l.length > 0)) {
              const spaceIdx = line.indexOf(" ")
              if (spaceIdx > 0) {
                commitLog.push({
                  sha: line.slice(0, spaceIdx),
                  subject: line.slice(spaceIdx + 1),
                })
              }
            }
          }
          diffStat = exec(["diff", "--stat", `${mergeBase}..HEAD`], cwd)
        } catch {
          // Could not compute merge-base — likely no origin/main.
        }

        // Originating issue from .openspec.yaml.
        let originatingIssue: number | null = null
        try {
          const openspecPath = resolve(cwd, ".openspec.yaml")
          const openspecContent = readFileSync(openspecPath, "utf-8")
          const issueMatch = openspecContent.match(
            /originating_issue:\s*(\d+)/,
          )
          if (issueMatch) {
            originatingIssue = parseInt(issueMatch[1], 10)
          }
        } catch {
          // No .openspec.yaml — field stays null.
        }

        // Tier-routing issue number (unleash-tier-routing). The route
        // decision records the originating issue in the branch-scoped
        // uf.unleash checkpoint state, which is more precise than the
        // repo-root .openspec.yaml — it takes precedence when present.
        try {
          const routeBranch = exec(
            ["rev-parse", "--abbrev-ref", "HEAD"],
            cwd,
          )
          const routeSlugged = sanitizeSlug(routeBranch)
          const statePath = resolve(
            cwd,
            `.uf/progress/${routeSlugged}/uf.unleash.json`,
          )
          const stateContent = readFileSync(statePath, "utf-8")
          const state = JSON.parse(stateContent) as {
            completed_steps?: unknown
            data?: { issue_number?: unknown }
          }
          // Fail closed: only a recorded tier-routing step carrying a
          // valid positive integer issue number overrides .openspec.yaml.
          if (
            Array.isArray(state.completed_steps) &&
            state.completed_steps.includes("tier-routing") &&
            typeof state.data?.issue_number === "number" &&
            Number.isInteger(state.data.issue_number) &&
            state.data.issue_number > 0
          ) {
            originatingIssue = state.data.issue_number
          }
        } catch {
          // No route-decision state — the .openspec.yaml value stands.
        }

        // Unleash summary artifact.
        let unleashSummary: Record<string, unknown> | null = null
        try {
          const branch = exec(
            ["rev-parse", "--abbrev-ref", "HEAD"],
            cwd,
          )
          const slugged = sanitizeSlug(branch)
          const summaryPath = resolve(
            cwd,
            `.uf/artifacts/unleash-summary/${slugged}.json`,
          )
          const content = readFileSync(summaryPath, "utf-8")
          unleashSummary = JSON.parse(content) as Record<string, unknown>
        } catch {
          // No unleash summary — field stays null.
        }

        const data = {
          existingPr,
          isFork,
          forkParent,
          templateSections,
          commitLog,
          diffStat,
          originatingIssue,
          unleashSummary,
        }

        return { output: JSON.stringify(success(data)) }
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : String(err)
        return {
          output: JSON.stringify(
            failure(msg, { retryable: false, code: "PR_CONTEXT_ERROR" }),
          ),
        }
      }
    },
  })
}

// ---------------------------------------------------------------------------
// 7. uf_finale_create_pr — Create a PR with secure temp file lifecycle
// ---------------------------------------------------------------------------

/**
 * Factory for the uf_finale_create_pr tool.
 *
 * @param exec - Injectable git executor for command execution.
 * @param cwd - Working directory for git operations.
 * @returns The uf_finale_create_pr tool.
 */
export function createUfFinaleCreatePrTool(
  exec: GitExec,
  cwd: string,
): ReturnType<typeof tool> {
  return tool({
    description:
      "Create a GitHub pull request. Uses a secure temp file for the PR " +
      "body to avoid shell injection. Optionally targets a fork parent repo.",
    args: {
      title: z.string().describe("PR title"),
      body: z.string().describe("PR body content (Markdown)"),
      targetRepo: z.string().optional().describe(
        "Optional target repository (owner/repo) for fork PRs",
      ),
    },
    execute: async (args: {
      title: string
      body: string
      targetRepo?: string
    }) => {
      // Step 0: Validate targetRepo format before any side effects.
      if (args.targetRepo) {
        if (!/^[a-zA-Z0-9._-]+\/[a-zA-Z0-9._-]+$/.test(args.targetRepo)) {
          return {
            output: JSON.stringify(
              failure(
                `Invalid targetRepo format: expected owner/repo`,
                { retryable: false, code: "INVALID_TARGET_REPO" },
              ),
            ),
          }
        }
      }

      let tempDir: string | null = null
      try {
        // Step 1: Create temp dir.
        try {
          tempDir = mkdtempSync(join(tmpdir(), "uf-finale-"))
        } catch (tmpErr: unknown) {
          const msg =
            tmpErr instanceof Error ? tmpErr.message : String(tmpErr)
          return {
            output: JSON.stringify(
              failure(`Could not create temp directory: ${msg}`, {
                code: "TEMP_FILE_ERROR",
              }),
            ),
          }
        }

        // Step 2: Write body to temp file with restricted permissions.
        const bodyPath = join(tempDir, "pr-body.md")
        try {
          writeFileSync(bodyPath, args.body, { mode: 0o600 })
        } catch (writeErr: unknown) {
          const msg =
            writeErr instanceof Error ? writeErr.message : String(writeErr)
          return {
            output: JSON.stringify(
              failure(`Could not write PR body to temp file: ${msg}`, {
                code: "TEMP_FILE_ERROR",
              }),
            ),
          }
        }

        // Step 3: Execute gh pr create.
        // targetRepo was validated in Step 0 before any side effects.
        const repoFlag = args.targetRepo
          ? ` --repo ${args.targetRepo}`
          : ""
        // Shell-escape the title to prevent injection via backticks,
        // $(), ${}, and double quotes.
        const escapedTitle = args.title
          .replace(/\\/g, "\\\\")
          .replace(/"/g, '\\"')
          .replace(/`/g, "\\`")
          .replace(/\$\(/g, "\\$(")
          .replace(/\$\{/g, "\\${")
        const cmd =
          `gh pr create --title "${escapedTitle}" --body-file "${bodyPath}"${repoFlag}`

        const output = execSync(cmd, {
          cwd,
          encoding: "utf-8",
          stdio: ["pipe", "pipe", "pipe"],
        }).trim()

        // Step 4: Parse output for PR number and URL.
        // gh pr create outputs the PR URL on success.
        const urlMatch = output.match(
          /https:\/\/github\.com\/[^\s]+\/pull\/(\d+)/,
        )
        const number = urlMatch ? parseInt(urlMatch[1], 10) : 0
        const url = urlMatch ? urlMatch[0] : output

        return {
          output: JSON.stringify(success({ number, url })),
        }
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : String(err)
        return {
          output: JSON.stringify(
            failure(msg, { retryable: false, code: "PR_CREATE_ERROR" }),
          ),
        }
      } finally {
        // Step 5: Clean up temp file in finally block.
        if (tempDir) {
          try {
            rmSync(tempDir, { recursive: true, force: true })
          } catch {
            // Best-effort cleanup.
          }
        }
      }
    },
  })
}

// ---------------------------------------------------------------------------
// 8. uf_finale_ci_poll — Poll CI checks until completion or timeout
// ---------------------------------------------------------------------------

/**
 * Per-invocation bound for each `gh` subprocess (FCP-FR-001, design D2).
 *
 * Matches review-dispatch's `GH_CLI_TIMEOUT_MS` (30 seconds) so a hung gh
 * process cannot wedge the poll loop or suppress `CI_POLL_TIMEOUT`. The
 * value is normative: FCP-FR-001 pins a bound of at most 30 seconds.
 */
const GH_CLI_TIMEOUT_MS = 30_000

/**
 * stderr marker gh emits for a PR with zero checks (FCP-FR-002).
 *
 * Verified shape (gh 2.91.0, 2026-10-22): `gh pr checks <N> --json
 * name,state,bucket,link` exits 1 with EMPTY stdout and this message on
 * stderr — gh does not emit `[]` for a checkless PR. The marker is
 * matched against stderr only; array stdout remains data regardless of
 * stderr.
 */
const NO_CHECKS_REPORTED_PATTERN = /no checks reported/i

/**
 * stderr pattern indicating the PR number does not resolve (FCP-FR-002).
 *
 * Verified against gh 2.91.0 (2026-10-22): `gh pr checks` reports
 * "Could not resolve to a PullRequest with the number of N" on stderr —
 * the only verified unresolvable-PR shape. The pattern deliberately
 * matches only that phrase: looser "not found" alternatives (carried by
 * review-dispatch's prior art) misclassify unrelated gh failures as a
 * non-retryable PR_NOT_FOUND, suppressing the retry semantics a
 * transient error warrants. Matched against stderr only.
 */
const PR_CHECKS_NOT_FOUND_PATTERN = /could not resolve to a pullrequest/i

/** gh check `bucket` values this poller recognizes (FCP-FR-003). */
const KNOWN_POLL_BUCKETS: ReadonlySet<string> = new Set([
  "pass",
  "fail",
  "pending",
  "skipping",
  "cancel",
])

/** Result of an exit-code-tolerant gh invocation. */
interface GhCommandResult {
  readonly stdout: string
  readonly stderr: string
  readonly exitCode: number
}

/**
 * Run a `gh` CLI command via Bun.spawn WITHOUT throwing on non-zero exit.
 *
 * Twin: review-dispatch's `runGhCommandTolerant`
 * (`.opencode/plugins/review-dispatch/index.ts`) is the prior-art first
 * consumer. This module-local copy is the second consumer; a third
 * consumer MUST trigger extraction into `.opencode/lib/` (design D2/R4).
 * Argument arrays remove the shell layer; `AbortSignal.timeout` bounds
 * each invocation (FCP-FR-001). Divergence from the twin: this copy
 * binds every invocation to `cwd` because uf-finale's tools are
 * cwd-parameterized — the plugin registers each tool with
 * `input.worktree || input.directory`, so the checks poll MUST resolve
 * the same repository as the `gh pr view` pre-check and the
 * `.github/workflows` probe rather than inherit the plugin host
 * process's working directory (FCP-FR-001).
 *
 * @param args CLI arguments (e.g. ["pr", "checks", "123", "--json", ...]).
 * @param cwd Working directory for the gh invocation — repository
 *   resolution MUST match the tool's other gh/git calls.
 * @returns stdout, stderr, and the exit code.
 */
async function runGhCommandTolerant(
  args: readonly string[],
  cwd: string,
): Promise<GhCommandResult> {
  const process = Bun.spawn(["gh", ...args], {
    stdout: "pipe",
    stderr: "pipe",
    cwd,
    signal: AbortSignal.timeout(GH_CLI_TIMEOUT_MS),
  })

  const [stdout, stderr, exitCode] = await Promise.all([
    new Response(process.stdout).text(),
    new Response(process.stderr).text(),
    process.exited,
  ])

  return { stdout, stderr, exitCode }
}

/**
 * Parse text as a JSON array, or null when it does not parse as one.
 *
 * On ANY exit code, stdout that parses as a JSON array is check-status
 * data (FCP-FR-001); anything else falls through to the stderr marker
 * checks and then the generic failure.
 *
 * @param text The gh process's stdout.
 * @returns The parsed array, or null when stdout is not a JSON array.
 */
function tryParseJsonArray(text: string): unknown[] | null {
  try {
    const parsed: unknown = JSON.parse(text)
    return Array.isArray(parsed) ? parsed : null
  } catch {
    return null
  }
}

/** A parsed `gh pr checks` entry for the fields the poller requests. */
interface PollCheck {
  readonly name: string
  readonly state: string
  readonly bucket: string
  readonly link: string
}

/** Map a raw parsed entry to defensive field defaults (missing bucket -> ""). */
function mapPollCheck(entry: unknown): PollCheck {
  const check = (entry ?? {}) as Partial<PollCheck>
  return {
    name: check.name ?? "",
    state: check.state ?? "",
    bucket: check.bucket ?? "",
    link: check.link ?? "",
  }
}

/**
 * Build the zero-checks outcome, choosing the workflows branch from the
 * presence of `.github/workflows/` (FCP-FR-002, design D5).
 *
 * @param cwd Working directory used to probe for workflows.
 * @returns The `{output}` envelope for the zero-checks status.
 */
function noChecksResult(cwd: string): { output: string } {
  const workflowsConfigured = existsSync(resolve(cwd, ".github/workflows"))
  if (workflowsConfigured) {
    return {
      output: JSON.stringify(
        success({
          status: "no-checks-workflows-exist",
          failedChecks: [],
          mergeable: true,
          workflowsConfigured: true,
          skipReason:
            "No CI checks detected but .github/workflows/ exists — " +
            "checks may not be triggered for this PR type",
        }),
      ),
    }
  }
  return {
    output: JSON.stringify(
      success({
        status: "no-checks-no-workflows",
        failedChecks: [],
        mergeable: true,
        workflowsConfigured: false,
        skipReason:
          "No CI checks detected and no .github/workflows/ directory found",
      }),
    ),
  }
}

/**
 * Default CI watch for `uf_finale_ci_poll`, in minutes. The
 * /uf.run-pipeline-plan finale delegation's wall clock and the idle
 * watcher's tool deferral must both outlast it (issue #1577);
 * finale-delegation-budget.test.ts pins that relationship.
 */
export const CI_POLL_DEFAULT_TIMEOUT_MINUTES = 15

/**
 * Factory for the uf_finale_ci_poll tool.
 *
 * @param exec - Injectable git executor for command execution.
 * @param cwd - Working directory for git operations.
 * @returns The uf_finale_ci_poll tool.
 */
export function createUfFinaleCiPollTool(
  exec: GitExec,
  cwd: string,
): ReturnType<typeof tool> {
  return tool({
    description:
      "Poll CI checks for a PR until all complete or timeout. Reports " +
      "pass/fail/conflict status with failed check details.",
    args: {
      prNumber: z.number().describe("PR number to poll CI checks for"),
      timeoutMinutes: z.number().optional().describe(
        `Timeout in minutes (default: ${CI_POLL_DEFAULT_TIMEOUT_MINUTES})`,
      ),
    },
    execute: async (args: {
      prNumber: number
      timeoutMinutes?: number
    }) => {
      // Runtime validation for prNumber to prevent shell injection.
      const pr = Math.floor(Number(args.prNumber))
      if (!Number.isFinite(pr) || pr < 1 || pr > 999999) {
        return {
          output: JSON.stringify(
            failure("Invalid PR number", {
              retryable: false,
              code: "INVALID_PR_NUMBER",
            }),
          ),
        }
      }

      const timeout = (args.timeoutMinutes ?? CI_POLL_DEFAULT_TIMEOUT_MINUTES) * 60 * 1000
      const pollInterval = 30 * 1000
      const startTime = Date.now()

      try {
        // Check for merge conflicts first.
        try {
          const prViewOutput = execSync(
            `gh pr view ${pr} --json mergeable,mergeStateStatus`,
            { cwd, encoding: "utf-8", stdio: ["pipe", "pipe", "pipe"] },
          ).trim()
          const prView = JSON.parse(prViewOutput) as {
            mergeable: string
            mergeStateStatus: string
          }
          if (prView.mergeable === "CONFLICTING") {
            return {
              output: JSON.stringify(
                success({
                  status: "conflict",
                  failedChecks: [],
                  mergeable: false,
                  workflowsConfigured: true,
                }),
              ),
            }
          }
        } catch {
          // Could not check mergeability — continue to check polling.
        }

        // Polling loop.
        while (Date.now() - startTime < timeout) {
          let result: GhCommandResult
          try {
            result = await runGhCommandTolerant(
              [
                "pr",
                "checks",
                String(pr),
                "--json",
                "name,state,bucket,link",
              ],
              cwd,
            )
          } catch (pollErr: unknown) {
            const msg =
              pollErr instanceof Error ? pollErr.message : String(pollErr)
            return {
              output: JSON.stringify(
                failure(`gh CLI error: ${msg}`, {
                  retryable: true,
                  code: "GH_CLI_ERROR",
                }),
              ),
            }
          }

          const checks = tryParseJsonArray(result.stdout.trim())

          if (checks === null) {
            // Not a JSON array: the stderr markers take precedence over the
            // generic non-array rule (FCP-FR-001/FCP-FR-002). Array stdout is
            // data on any exit code regardless of stderr.
            if (NO_CHECKS_REPORTED_PATTERN.test(result.stderr)) {
              return noChecksResult(cwd)
            }
            if (PR_CHECKS_NOT_FOUND_PATTERN.test(result.stderr)) {
              // Echo gh's stderr so the classification is diagnosable
              // from the failure envelope, mirroring the GH_CLI_ERROR
              // path below (FCP-FR-002).
              const detail = result.stderr.trim()
              return {
                output: JSON.stringify(
                  failure(
                    `PR #${pr} not found in the current repository` +
                      (detail ? `: ${detail}` : ""),
                    {
                      retryable: false,
                      code: "PR_NOT_FOUND",
                    },
                  ),
                ),
              }
            }
            const detail =
              result.stderr.trim() ||
              `gh pr checks stdout was not a JSON array (exit ${result.exitCode}): ` +
                JSON.stringify(result.stdout.trim().slice(0, 200))
            return {
              output: JSON.stringify(
                failure(`gh CLI error: ${detail}`, {
                  retryable: true,
                  code: "GH_CLI_ERROR",
                }),
              ),
            }
          }

          if (checks.length === 0) {
            // A parsed empty array is honored should a future gh emit `[]`.
            return noChecksResult(cwd)
          }

          const parsedChecks = checks.map(mapPollCheck)

          // Still pending — wait before the next poll (FCP-FR-003).
          if (parsedChecks.some((check) => check.bucket === "pending")) {
            await new Promise((r) => setTimeout(r, pollInterval))
            continue
          }

          // All terminal: fail/cancel and unknown vocabulary fail closed so
          // drift surfaces immediately instead of exhausting the timeout.
          const failed = parsedChecks.filter(
            (check) =>
              check.bucket === "fail" ||
              check.bucket === "cancel" ||
              !KNOWN_POLL_BUCKETS.has(check.bucket),
          )

          if (failed.length === 0) {
            return {
              output: JSON.stringify(
                success({
                  status: "pass",
                  failedChecks: [],
                  mergeable: true,
                  workflowsConfigured: true,
                }),
              ),
            }
          }

          const failedChecks = failed.map((check) => ({
            name: check.name,
            conclusion: check.state,
            url: check.link,
          }))
          return {
            output: JSON.stringify(
              success({
                status: "fail",
                failedChecks,
                mergeable: false,
                workflowsConfigured: true,
              }),
            ),
          }
        }

        // Timeout reached.
        return {
          output: JSON.stringify(
            failure(
              `CI checks did not complete within ${args.timeoutMinutes ?? CI_POLL_DEFAULT_TIMEOUT_MINUTES} minutes`,
              { retryable: true, code: "CI_POLL_TIMEOUT" },
            ),
          ),
        }
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : String(err)
        return {
          output: JSON.stringify(
            failure(msg, { retryable: false, code: "CI_POLL_ERROR" }),
          ),
        }
      }
    },
  })
}

// ---------------------------------------------------------------------------
// 9. uf_finale_return_to_main — Checkout main and pull
// ---------------------------------------------------------------------------

/**
 * Factory for the uf_finale_return_to_main tool.
 *
 * @param exec - Injectable git executor for command execution.
 * @param cwd - Working directory for git operations.
 * @returns The uf_finale_return_to_main tool.
 */
export function createUfFinaleReturnToMainTool(
  exec: GitExec,
  cwd: string,
): ReturnType<typeof tool> {
  return tool({
    description:
      "Return to the main branch by checking out main and pulling " +
      "latest changes.",
    execute: async () => {
      try {
        exec(["checkout", "main"], cwd)
        exec(["pull"], cwd)
        return { output: JSON.stringify(success({ success: true })) }
      } catch (err: unknown) {
        const msg = err instanceof Error ? err.message : String(err)
        return {
          output: JSON.stringify(
            failure(msg, { retryable: false, code: "RETURN_TO_MAIN_ERROR" }),
          ),
        }
      }
    },
  })
}

// ---------------------------------------------------------------------------
// Plugin entry point
// ---------------------------------------------------------------------------

/** UF Finale plugin — provides composite tools for the /uf.finale workflow. */
const UfFinalePlugin = {
  id: "uf-finale",
  server: async (input) => {
    const cwd = input.worktree || input.directory
    return {
      tool: {
        uf_finale_startup: createUfFinaleStartupTool(defaultGitExec, cwd),
        uf_finale_stage: createUfFinaleStageTool(defaultGitExec, cwd),
        uf_finale_commit_context: createUfFinaleCommitContextTool(defaultGitExec, cwd),
        uf_finale_base_state: createUfFinaleBaseStateTool(defaultGitExec, cwd),
        uf_finale_push_state: createUfFinalePushStateTool(defaultGitExec, cwd),
        uf_finale_pr_context: createUfFinalePrContextTool(defaultGitExec, cwd),
        uf_finale_create_pr: createUfFinaleCreatePrTool(defaultGitExec, cwd),
        uf_finale_ci_poll: createUfFinaleCiPollTool(defaultGitExec, cwd),
        uf_finale_return_to_main: createUfFinaleReturnToMainTool(defaultGitExec, cwd),
      },
    }
  },
} satisfies PluginModule

export default UfFinalePlugin
