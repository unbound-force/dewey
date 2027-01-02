/**
 * Shared gh-CLI subprocess seams for the review-dispatch v1/v2 port
 * (OpenSpec change port-review-dispatch-v1-v2, FR-009 step (a), UF-FR-015).
 *
 * review-dispatch's gh-backed tool cores (fetch_pr_review_context,
 * fetch_pr_checks, fetch_failed_run_logs, fetch_gaze_ci_report,
 * assess_quality_gates, resolve_review_mode, and their prologue probe)
 * shell out through the same three primitives: a throw-on-failure runner
 * (`runGhCommand`), an exit-code-tolerant twin (`runGhCommandTolerant`),
 * and an availability probe (`ensureGhAvailable`). Until now those
 * primitives lived module-local in
 * `.opencode/plugins/review-dispatch/index.ts`, whose own doc comment
 * (the `runGhCommandTolerant` twin note) already ruled that a third
 * consumer MUST extract them into `.opencode/lib/` rather than copy them
 * again — the v2 adapter port is that consumer: both adapters must call
 * ONE core per tool, and those cores need a runtime-agnostic gh seam
 * they can share (UF-FR-015: no duplication between adapters).
 *
 * Runtime-agnostic contracts (FR-010):
 * - `Bun.spawn` is resolved from `globalThis` at CALL time through a
 *   narrow local type (the `createBunYamlParser` pattern in
 *   `reviewer-manifest.ts`), so the module carries no Bun types at
 *   compile time, the module loads under any runtime, and the existing
 *   test fakes that patch `globalThis.Bun.spawn` keep working.
 * - Every call site stays an argument array — `["gh", ...args]` or
 *   `["which", "gh"]` — never a shell string, never BunShell
 *   (design D5 / UF-FR-018: verify, don't replace).
 * - `createGhCliRunner(spawn)` lets callers inject the spawn seam so
 *   fakes can intercept gh calls on both adapter paths without touching
 *   the global (FR-009 step (d): route calls through injected gh seams).
 *
 * This module deliberately holds no tool business logic: only the
 * subprocess seam, its error classification, and the pure helpers every
 * gh-backed fetch core shares (base-repository derivation, JSON-array
 * parsing, check-bucket eligibility).
 */

import { classifyGhFailure } from "./gh-error.js"

// ── Types ────────────────────────────────────────────────────

/** The subset of a Bun.spawn result the gh seams consume. */
export interface GhSpawnProcess {
  /** Standard output as a byte stream (read via `Response(...).text()`). */
  readonly stdout: ReadableStream<Uint8Array>
  /** Standard error as a byte stream (read via `Response(...).text()`). */
  readonly stderr: ReadableStream<Uint8Array>
  /** Resolves to the process's exit code; rejects when the signal aborts. */
  readonly exited: Promise<number>
}

/** Options the gh seams pass to every spawn call. */
export interface GhSpawnOptions {
  /** Pipe both streams so `Promise.all` can drain them concurrently. */
  readonly stdout: "pipe"
  /** Pipe both streams so `Promise.all` can drain them concurrently. */
  readonly stderr: "pipe"
  /** Bounded abort signal; expiry kills the process and rejects `exited`. */
  readonly signal: AbortSignal
}

/**
 * Spawn seam: one subprocess invocation with an argument array.
 *
 * The default implementation resolves `Bun.spawn` from the global runtime
 * at call time; tests and the v2 adapter path may inject their own.
 */
export type GhSpawn = (args: readonly string[], options: GhSpawnOptions) => GhSpawnProcess

/** Raw streams and exit code of one tolerant gh invocation. */
export interface GhCommandResult {
  /** The process's stdout text. */
  readonly stdout: string
  /** The process's stderr text. */
  readonly stderr: string
  /** The process's exit code; gh reports failures and pending states non-zero. */
  readonly exitCode: number
}

/** Structured error shape the gh-backed fetch cores return on failure. */
export interface FetchContextError {
  /** Discriminant: always true on the error arm. */
  readonly error: true
  /** Machine-parseable failure code (shared gh-error table or caller fallback). */
  readonly code: string
  /** Human-readable failure detail. */
  readonly message: string
  /** Whether re-invoking the call can succeed without other changes. */
  readonly retryable: boolean
}

/** PR-repair eligibility derived from observed gh check buckets. */
export type PrChecksEligibility = "failing" | "pending" | "passing"

// ── Constants ────────────────────────────────────────────────

/** Default bounded abort timeout for one gh CLI invocation (30 seconds). */
export const GH_CLI_TIMEOUT_MS = 30_000

/** Bounded abort timeout for the `which gh` availability probe (5 seconds). */
export const GH_AVAILABILITY_PROBE_TIMEOUT_MS = 5_000

/**
 * Check buckets gh documents: pass, fail, pending, skipping, cancel.
 * Anything else is unknown and classifies fail-closed as pending
 * (design D4 / risk R5: an unrecognized status never proceeds to fixing).
 */
export const KNOWN_CHECK_BUCKETS: ReadonlySet<string> = new Set(["pass", "fail", "pending", "skipping", "cancel"])

// ── Bun.spawn resolution ─────────────────────────────────────

/**
 * Resolve `Bun.spawn` from the global runtime at call time.
 *
 * Per-call global lookup (the `createBunYamlParser` pattern) keeps this
 * module runtime-agnostic and lets tests patch `globalThis.Bun.spawn`
 * after the module loaded. The v2 plugin runtime is Bun (spike R7 /
 * 039 FR-011), so the default path keeps the verified `Bun.spawn`
 * argument-array call sites exactly as the v1 plugin's own copies.
 *
 * @returns The global `Bun.spawn` function.
 * @throws When the Bun runtime (and no injected seam) is present without `spawn`.
 */
function bunSpawnAtCallTime(args: readonly string[], options: GhSpawnOptions): GhSpawnProcess {
  type BunSpawnRuntime = { readonly spawn?: GhSpawn }
  const runtime = globalThis as typeof globalThis & { readonly Bun?: BunSpawnRuntime }
  const spawn = runtime.Bun?.spawn
  if (typeof spawn !== "function") {
    throw new Error("Bun.spawn is unavailable in this runtime")
  }
  return spawn(args, options)
}

// ── Error builders ───────────────────────────────────────────

/**
 * Build the Error for a failed `gh` invocation, annotated with the
 * structured `ghCode` and `retryable` properties for classifyError.
 *
 * Classification delegates to the shared `classifyGhFailure` table
 * (`./gh-error.ts`) so every plugin family reports identical codes for
 * identical failures (FRR-FR-001, issue #1023 MEDIUM 3). Semantics:
 * stderr text keys (timeout, rate limit, authentication) first; gh's
 * documented exit code 4 ("a command requires authentication") as the
 * fallback authentication signal.
 *
 * @param stderr The gh process's stderr text.
 * @param exitCode The gh process's exit code.
 * @returns An Error whose `ghCode` and `retryable` properties classify the failure.
 */
export function ghFailureError(stderr: string, exitCode: number): Error & { ghCode: string; retryable: boolean } {
  const { code, retryable } = classifyGhFailure({ stderr, exitCode })
  const detail = stderr.trim()
  const message =
    code === "timeout"
      ? `gh CLI timed out: ${detail}`
      : code === "rate_limited"
        ? `GitHub API rate limited: ${detail}`
        : code === "gh_auth_failed"
          ? `gh CLI is not authenticated (exit ${exitCode}): ${detail}`
          : `gh CLI failed (exit ${exitCode}): ${detail}`
  return Object.assign(new Error(message), { ghCode: code, retryable })
}

/**
 * Classify a caught error into a structured FetchContextError.
 *
 * Detects AbortSignal timeout errors, gh-annotated error codes, and
 * falls back to the caller's code for unknown failures.
 *
 * @param error The thrown value from a gh call.
 * @param fallbackCode Failure code for errors without a shared classification.
 * @param fallbackMessage Failure message for non-Error throwables.
 * @returns The structured error the tool envelope carries.
 */
export function classifyError(error: unknown, fallbackCode: string, fallbackMessage: string): FetchContextError {
  if (error instanceof DOMException && error.name === "AbortError") {
    return { error: true, code: "timeout", message: "gh CLI call timed out", retryable: true }
  }
  if (error instanceof Error) {
    const annotated = error as Error & { ghCode?: string; retryable?: boolean }
    if (annotated.ghCode !== undefined) {
      // Retryability travels with the shared classification
      // (ghFailureError annotates both from classifyGhFailure), so
      // a code added to the shared table keeps its retryability
      // here without further edits.
      return {
        error: true,
        code: annotated.ghCode,
        message: error.message,
        retryable: annotated.retryable ?? false,
      }
    }
    return { error: true, code: fallbackCode, message: error.message, retryable: false }
  }
  return { error: true, code: fallbackCode, message: fallbackMessage, retryable: false }
}

// ── Runners ──────────────────────────────────────────────────

/** The two gh invocation styles every gh-backed tool core shares. */
export interface GhCliRunner {
  /**
   * Run a `gh` CLI command via Bun.spawn with an argument array, throwing
   * on non-zero exit, timeout, or rate-limit detection.
   *
   * @param args CLI arguments (e.g. ["pr", "view", "123", "--json", "..."]).
   * @param timeoutMs Bounded abort timeout in milliseconds; defaults to
   *   GH_CLI_TIMEOUT_MS. Callers whose single spawn fans out into several
   *   sequential HTTP round trips (e.g. `gh api --paginate`) pass their own
   *   conservative named constant so a hung GitHub API cannot stall the
   *   consuming command.
   * @returns Resolved stdout as a UTF-8 string.
   * @throws On non-zero exit, timeout, or rate-limit detection.
   */
  readonly runGhCommand: (args: readonly string[], timeoutMs?: number) => Promise<string>
  /**
   * Run a `gh` CLI command via Bun.spawn WITHOUT throwing on non-zero exit.
   *
   * `gh pr checks` exits non-zero when checks fail or are pending (gh
   * documents exit 8 for pending) while still printing the authoritative
   * JSON array to stdout, so the caller decides what counts as data.
   * AbortSignal timeouts still reject and classify as `timeout`. Uses
   * Bun.spawn argument arrays exactly like runGhCommand — no shell layer,
   * so untrusted check names and links cannot inject.
   *
   * @param args CLI arguments (e.g. ["pr", "checks", "123", "--json", "..."]).
   * @returns stdout, stderr, and the exit code.
   */
  readonly runGhCommandTolerant: (args: readonly string[]) => Promise<GhCommandResult>
}

/**
 * Spawn one gh (or probe) subprocess and drain its streams.
 *
 * Shared body of both runner styles: pipes both streams, awaits the
 * concurrent stream/exit triple, and returns it for the caller to
 * interpret. Timeout aborts reject through `exited` exactly as Bun
 * documents, so callers classify them via classifyError.
 *
 * @param spawn The spawn seam to invoke.
 * @param argv The full argument array, argv[0] being the binary.
 * @param timeoutMs Bounded abort timeout in milliseconds.
 * @returns The drained streams and exit code.
 */
async function drainGhProcess(
  spawn: GhSpawn,
  argv: readonly string[],
  timeoutMs: number,
): Promise<GhCommandResult> {
  const process = spawn(argv, {
    stdout: "pipe",
    stderr: "pipe",
    signal: AbortSignal.timeout(timeoutMs),
  })

  const [stdout, stderr, exitCode] = await Promise.all([
    new Response(process.stdout).text(),
    new Response(process.stderr).text(),
    process.exited,
  ])

  return { stdout, stderr, exitCode }
}

/**
 * Build a gh runner over a spawn seam.
 *
 * @param spawn The spawn seam; defaults to `Bun.spawn` resolved from the
 *   global runtime at call time so global-patching fakes keep working.
 * @returns The throw-on-failure and tolerant runner pair.
 */
export function createGhCliRunner(spawn: GhSpawn = bunSpawnAtCallTime): GhCliRunner {
  return {
    runGhCommand: async (args: readonly string[], timeoutMs: number = GH_CLI_TIMEOUT_MS): Promise<string> => {
      const { stdout, stderr, exitCode } = await drainGhProcess(spawn, ["gh", ...args], timeoutMs)
      if (exitCode !== 0) {
        // AbortSignal timeouts already rejected the drain above; only
        // gh-reported failures reach this throw.
        throw ghFailureError(stderr, exitCode)
      }
      return stdout
    },
    runGhCommandTolerant: async (args: readonly string[]): Promise<GhCommandResult> =>
      drainGhProcess(spawn, ["gh", ...args], GH_CLI_TIMEOUT_MS),
  }
}

/** The default runner: `Bun.spawn` resolved from the global at call time. */
export const defaultGhCliRunner: GhCliRunner = createGhCliRunner()

/**
 * Run a `gh` CLI command via Bun.spawn with an argument array.
 *
 * Drop-in module-level form of the default runner's throw-on-failure
 * style, matching the v1 plugin's module-local `runGhCommand` contract
 * so the adapters can adopt it without behavior drift.
 *
 * @param args CLI arguments (e.g. ["pr", "view", "123", "--json", "..."]).
 * @param timeoutMs Bounded abort timeout in milliseconds; defaults to GH_CLI_TIMEOUT_MS.
 * @returns Resolved stdout as a UTF-8 string.
 * @throws On non-zero exit, timeout, or rate-limit detection.
 */
export async function runGhCommand(args: readonly string[], timeoutMs: number = GH_CLI_TIMEOUT_MS): Promise<string> {
  return defaultGhCliRunner.runGhCommand(args, timeoutMs)
}

/**
 * Run a `gh` CLI command via Bun.spawn WITHOUT throwing on non-zero exit.
 *
 * Drop-in module-level form of the default runner's exit-code-tolerant
 * style, matching the v1 plugin's module-local `runGhCommandTolerant`
 * contract. AbortSignal timeouts still reject and classify as `timeout`.
 *
 * @param args CLI arguments (e.g. ["pr", "checks", "123", "--json", "..."]).
 * @returns stdout, stderr, and the exit code.
 */
export async function runGhCommandTolerant(args: readonly string[]): Promise<GhCommandResult> {
  return defaultGhCliRunner.runGhCommandTolerant(args)
}

// ── Availability probe ───────────────────────────────────────

/** Injected seams the availability probe accepts. */
export interface GhAvailabilityDependencies {
  /** Spawn seam for the `which gh` probe; defaults to Bun.spawn at call time. */
  readonly spawn?: GhSpawn
  /** Throw-on-failure gh runner used for `gh auth status`; defaults to the module runner. */
  readonly runGhCommand?: (args: readonly string[], timeoutMs?: number) => Promise<string>
}

/**
 * Verify the gh CLI is installed and authenticated before any fetch.
 *
 * Prologue shared by every gh-backed tool: `which gh` fails fast with
 * `gh_not_found` and `gh auth status` with `gh_auth_failed`, so the
 * consuming commands can map both to their existing STOP messages.
 *
 * @param deps Optional spawn and runner seams for injection on either adapter path.
 * @returns Null when gh is available and authenticated, else the structured error.
 */
export async function ensureGhAvailable(deps: GhAvailabilityDependencies = {}): Promise<FetchContextError | null> {
  const spawn = deps.spawn ?? bunSpawnAtCallTime
  const runCommand = deps.runGhCommand ?? runGhCommand
  try {
    const whichProcess = spawn(["which", "gh"], {
      stdout: "pipe",
      stderr: "pipe",
      signal: AbortSignal.timeout(GH_AVAILABILITY_PROBE_TIMEOUT_MS),
    })
    const whichExit = await whichProcess.exited
    if (whichExit !== 0) {
      return {
        error: true,
        code: "gh_not_found",
        message: "gh CLI not found in PATH. Install from https://cli.github.com/",
        retryable: false,
      }
    }
  } catch {
    return {
      error: true,
      code: "gh_not_found",
      message: "gh CLI not found in PATH. Install from https://cli.github.com/",
      retryable: false,
    }
  }

  try {
    await runCommand(["auth", "status"])
  } catch (error: unknown) {
    const message = error instanceof Error ? error.message : "gh auth status failed"
    return { error: true, code: "gh_auth_failed", message, retryable: false }
  }
  return null
}

// ── Pure helpers shared by the gh-backed fetch cores ─────────

/**
 * Derive the base repository (`owner/repo`) from a PR url.
 *
 * `gh pr view --json` exposes no `baseRepository` field, but the PR url
 * is always rooted at the base repository — on fork PRs the url names
 * the base while `headRepository` names the fork. Fork orientation is
 * therefore derivable by comparing `head_repository` with
 * `base_repository`.
 *
 * @param url PR url as returned by `gh pr view --json url`.
 * @returns The `owner/repo` base repository slug, or null when the url
 *   does not parse as a base-repository PR url.
 */
export function deriveBaseRepository(url: string): string | null {
  const match = /^https:\/\/github\.com\/([A-Za-z0-9_.-]+)\/([A-Za-z0-9_.-]+)\/pull\/\d+$/.exec(url)
  return match === null ? null : `${match[1]}/${match[2]}`
}

/**
 * Parse text as a JSON array, or null when it does not parse as one.
 *
 * On ANY exit code, stdout that parses as a JSON array is check-status
 * data; stdout that does not — unparseable, or parseable but not an
 * array — is a fetch failure, including exit 0, because gh exit codes
 * are not a reliable indicator of stdout parseability.
 *
 * @param text The gh process's stdout.
 * @returns The parsed array, or null when stdout is not a JSON array.
 */
export function tryParseJsonArray(text: string): unknown[] | null {
  try {
    const parsed: unknown = JSON.parse(text)
    return Array.isArray(parsed) ? parsed : null
  } catch {
    return null
  }
}

/**
 * Derive PR-repair eligibility from observed gh check buckets.
 *
 * `failing` when any check buckets as `fail`; `pending` when none fail
 * but any buckets as `pending`, `cancel`, or an unknown value (unknown
 * values also append a warning naming the value — fail-closed, so an
 * unrecognized status never proceeds to fixing); `passing` otherwise,
 * including when there are no checks at all. Repeated unknown buckets
 * warn once per distinct value.
 *
 * @param buckets The observed bucket value of each check.
 * @returns The eligibility classification and any unknown-bucket warnings.
 */
export function deriveCheckEligibility(buckets: ReadonlyArray<string>): {
  eligibility: PrChecksEligibility
  warnings: string[]
} {
  const warnings: string[] = []
  const warnedBuckets = new Set<string>()
  let failing = false
  let pending = false
  for (const bucket of buckets) {
    if (bucket === "fail") {
      failing = true
    } else if (bucket === "pending" || bucket === "cancel") {
      pending = true
    } else if (!KNOWN_CHECK_BUCKETS.has(bucket)) {
      pending = true
      if (!warnedBuckets.has(bucket)) {
        warnedBuckets.add(bucket)
        warnings.push(`unknown check bucket ${JSON.stringify(bucket)} classified as pending (fail-closed)`)
      }
    }
  }
  return { eligibility: failing ? "failing" : pending ? "pending" : "passing", warnings }
}
