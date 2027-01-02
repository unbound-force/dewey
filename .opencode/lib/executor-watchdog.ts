/**
 * Shared child-session watchdog for the plugin executors (#714).
 *
 * Owns everything both the v1 (agent-executor.ts) and v2
 * (agent-executor-v2.ts) paths need around the child session's
 * lifetime:
 *
 * - hierarchical budget resolution (a nested run never outlives the
 *   deadline its parent child session registered) and wall-clock
 *   creation, with the per-task deferral semantics
 *   (per-task-delegation-budgets D2)
 * - the activity probe (delegation-budget.ts) with its always-armed
 *   compaction-storm detector (DELEG-FR-002) and idle (no-progress)
 *   watchdog (DT-FR-002/014)
 * - the wall clock, parent-abort linkage, and best-effort child
 *   cleanup, plus the `timeoutDetails` envelope factory used on every
 *   limit-ended result
 *
 * The only client operation is the injected `interruptChild(id,
 * signal)` cleanup callback; everything else operates on the
 * structural ProbeClient (delegation-budget.ts), so both executors
 * share one implementation of the watchdog.
 */

import {
  ACTIVE_WINDOW_MS,
  DEFAULT_IDLE_POLL_MS,
  clampToBudget,
  idleDeferralExpired,
  probeSubtreeActivity,
  resolveInheritedDeadline,
  selectRunningTool,
  unregisterDeadline,
  unregisterProbeState,
  type RunningToolPart,
} from "./delegation-budget.js"
import type { ProbeClient } from "./delegation-budget.js"
import { normalizeStormThreshold } from "./model-matrix.js"
import type { BudgetClamp } from "./delegation-budget.js"
/**
 * Which limit ended a run (delegation-timeout-budgets D4,
 * compaction-storm D2): the wall clock, the idle (no-progress) window, an
 * exhausted inherited budget that prevented the run from starting, or the
 * compaction-storm threshold (one session's run of consecutive compactions
 * with no substantive progress, DELEG-FR-002).
 */
export type TimeoutKind = "wall_clock" | "idle" | "budget" | "storm"

/**
 * Advisory resume hint for a timed-out per-task delegation
 * (per-task-delegation-budgets design D3, PTB-FR-003): the files the
 * child touched and the tasks it marked complete since the delegation
 * started, assembled by diffing already-observable state — the
 * worktree diff or session file tracking and the tasks.md checkbox
 * state — never by semantic analysis, and never carrying message
 * content (Constitution V). The hint is advisory input to the
 * executor-owned bounded retry (DE-005): the retry prompt relays it
 * verbatim; no semantic merge is attempted.
 */
export interface PerTaskResumeHint {
  /** Repository-relative paths modified since the delegation started. */
  readonly files_modified: readonly string[]
  /** Task identifiers marked complete since the delegation started. */
  readonly tasks_completed: readonly string[]
}

/**
 * Limit details attached to runs that ended by a limit (timeout, storm,
 * or exhausted budget; design D4).
 */
export interface TimeoutDetails {
  readonly kind: TimeoutKind
  /** Wall clock actually applied, after any budget clamp. */
  readonly effective_ms: number
  /** Wall clock the caller requested. */
  readonly requested_ms: number
  /** True when the inherited parent budget reduced the wall clock. */
  readonly budget_clamped: boolean
  /** Idle window, or null when the idle watchdog was disabled. */
  readonly idle_timeout_ms: number | null
  /** Milliseconds from run start to the abort. */
  readonly elapsed_ms: number
  /** Milliseconds since the last observed activity change, or null when never probed. */
  readonly last_progress_ms_ago: number | null
  /** Progress observed within ACTIVE_WINDOW_MS of the abort; null when never probed. */
  readonly child_active: boolean | null
  /** A question tool call was pending in the subtree at the last probe. */
  readonly pending_question: boolean
  /**
   * Tool name of the running part with the lexicographically smallest
   * partId at abort time (DT-FR-015), validated against
   * RUNNING_TOOL_NAME_PATTERN; null when no part was running or the
   * selected name failed validation (invalid names are never carried
   * verbatim, Constitution V).
   */
  readonly running_tool: string | null
  /**
   * The storming session for `kind: "storm"` details — the counted session
   * holding the highest per-session run of consecutive compactions
   * (compaction-storm design D3, DELEG-FR-002) — or null for every
   * non-storm kind. Both storm paths record it at abort: the normalized
   * threshold is at least 2 and the fold pairs every positive maximum with
   * its holding session, so the id is present whenever a storm fires.
   */
  readonly storm_session_id: string | null
  /**
   * Advisory per-task resume hint (per-task-delegation-budgets D3,
   * PTB-FR-003): the files the child modified and the tasks it
   * completed since the delegation started. Present only on per-task
   * delegation results that ended by the wall clock, the idle
   * watchdog, or an exhausted budget; null when the underlying state
   * was unreadable (fail-closed, per D4 of #950). Absent for every
   * non-per-task caller.
   */
  readonly resume?: PerTaskResumeHint | null
}

/**
 * Timeout for the best-effort child interrupt issued during cleanup.
 * Keep in sync with the CLEANUP_ABORT_TIMEOUT_MS re-export in agent-executor.ts.
 */
export const CLEANUP_ABORT_TIMEOUT_MS = 5_000

/** Injected dependencies for one watchdog instance (one per child run). */
export interface ExecutorWatchdogDeps {
  readonly probeClient: ProbeClient
  readonly sessionID: string
  readonly directory: string
  readonly parentAbort: AbortSignal
  readonly timeoutMilliseconds: number
  /** Idle (no-progress) window in milliseconds; absent = disabled (storm detector stays armed). */
  readonly idleTimeoutMilliseconds?: number
  /** Activity probe interval (default DEFAULT_IDLE_POLL_MS). */
  readonly idlePollMilliseconds?: number
  /** Per-task wall-clock deferral (PTB-FR-002). */
  readonly deferWallClockWhileActive?: boolean
  /** Compaction-storm threshold, normalized on entry (DELEG-FR-002). */
  readonly stormThreshold?: number
  readonly now?: () => number
  /** Best-effort child cleanup on abort; called with a bounded cleanup signal. */
  readonly interruptChild: (sessionID: string, signal: AbortSignal) => Promise<void>
}

/** Mutable watchdog state, read by the executors' result shaping. */
export interface ExecutorWatchdog {
  readonly startedAt: number
  readonly budget: BudgetClamp
  readonly effectiveMilliseconds: number
  readonly linkedAbort: AbortController
  /** Set by the idle/storm/wall-clock detectors and by parent abort; first cause wins. */
  abortCause: "cancelled" | "timeout" | "idle" | "storm" | null
  readonly stormCompactions: number
  readonly stormSessionID: string | null
  /** True when the child run ended (v1: prompt settled; v2: wait returned). */
  settled: boolean
  /** The created child session id, or null before creation / after teardown. */
  childID: string | null
  /** Arm the wall clock, the activity probe, and the parent-abort listener. */
  arm(): void
  /** Mark the run as ended: settled = true and disarm the wall clock. */
  markSettled(): void
  /** Best-effort interrupt of the child with a 5s cleanup bound; chain-safe for repeat calls. */
  abortChild(): void
  /** Record a parent-initiated stop. */
  cancelFromParent(): void
  /** Build the timeout envelope for a limit-ended result. */
  timeoutDetails(kind: TimeoutKind, stormSession?: string | null): TimeoutDetails
  /** Clear timers/listeners and drop the child's budget and probe accounting. */
  dispose(): Promise<void>
}

/**
 * Create a watchdog for one child session run and resolve its budget.
 * Resolves the inherited deadline first (a nested run never outlives
 * its parent child session). Arming is deferred to `arm()`: call it
 * after the `budget.exhausted` early return, or the run executes
 * unwatched.
 */
export async function createExecutorWatchdog(deps: ExecutorWatchdogDeps): Promise<ExecutorWatchdog> {
  const now = deps.now ?? Date.now
  const startedAt = now()
  const idleMilliseconds = deps.idleTimeoutMilliseconds
  const deferWallClock = deps.deferWallClockWhileActive === true
  const stormThreshold = normalizeStormThreshold(deps.stormThreshold)
  let stormCompactions = 0
  let stormSessionID: string | null = null

  // Hierarchical budget (delegation-timeout-budgets D1): a nested run
  // never outlives the deadline its parent child session registered.
  const inheritedDeadline = await resolveInheritedDeadline(
    deps.probeClient,
    deps.sessionID,
    deps.directory,
    deps.parentAbort,
  )
  const budget = clampToBudget(deps.timeoutMilliseconds, inheritedDeadline, startedAt)
  const effectiveMilliseconds = budget.effectiveMs

  // Two progress anchors (DT-FR-013/014): lastFingerprintChangeAt feeds
  // the idle and deferral math (only a fingerprint change moves it),
  // while lastProgressAt additionally counts a running tool part as
  // activity within the deferral bound so the envelope's
  // last_progress_ms_ago and child_active reflect a quiet-but-healthy
  // long tool call.
  let lastProgressAt = startedAt
  let lastFingerprintChangeAt = startedAt
  let lastFingerprint: string | null = null
  let probed = false
  let pendingQuestion = false
  let runningTools: readonly RunningToolPart[] = []

  const watchdog: ExecutorWatchdog = {
    startedAt,
    budget,
    effectiveMilliseconds,
    linkedAbort: new AbortController(),
    abortCause: null,
    get stormCompactions() {
      return stormCompactions
    },
    get stormSessionID() {
      return stormSessionID
    },
    settled: false,
    childID: null,
    // arm/markSettled are attached at the end of createExecutorWatchdog,
    // after their disarming internals exist.
    arm: () => {},
    markSettled: () => {},
    abortChild,
    cancelFromParent,
    timeoutDetails,
    dispose,
  }

  function timeoutDetails(kind: TimeoutKind, stormSession: string | null = null): TimeoutDetails {
    const at = now()
    return {
      kind,
      effective_ms: effectiveMilliseconds,
      requested_ms: deps.timeoutMilliseconds,
      budget_clamped: budget.clamped,
      idle_timeout_ms: idleMilliseconds ?? null,
      elapsed_ms: at - startedAt,
      last_progress_ms_ago: probed ? at - lastProgressAt : null,
      child_active: !probed ? null : kind !== "idle" && at - lastProgressAt <= ACTIVE_WINDOW_MS,
      pending_question: pendingQuestion,
      running_tool: selectRunningTool(runningTools),
      // The storming session rides the envelope only on the storm kind;
      // every other kind carries null even if a call site passed a value
      // (design D3: non-null on both storm paths, null otherwise).
      storm_session_id: kind === "storm" ? stormSession : null,
    }
  }

  let cleanupAbort = Promise.resolve()
  function abortChild(): void {
    const id = watchdog.childID
    if (id === null) {
      return
    }
    cleanupAbort = cleanupAbort.then(async () => {
      const cleanupController = new AbortController()
      const cleanupTimeout = setTimeout(() => cleanupController.abort(), CLEANUP_ABORT_TIMEOUT_MS)
      try {
        await deps.interruptChild(id, cleanupController.signal)
      } catch {
        // Cleanup is best-effort because the primary cancellation result remains authoritative.
      } finally {
        clearTimeout(cleanupTimeout)
      }
    })
  }

  function cancelFromParent(): void {
    if (watchdog.abortCause !== null) {
      return
    }
    watchdog.abortCause = "cancelled"
    watchdog.linkedAbort.abort(deps.parentAbort.reason)
    abortChild()
  }

  // Wall clock with per-task deferral (per-task-delegation-budgets
  // D2, PTB-FR-002): in deferral mode an expired clock holds while
  // the child is progressing — activity within ACTIVE_WINDOW_MS,
  // which the probe maintains for running tool parts inside their
  // DT-FR-014 deferral bound — and re-arms for one activity window,
  // so the abort lands within one window of activity stopping and a
  // run whose probes keep failing (stale activity) cannot defer
  // forever. Out of deferral mode the clock stays absolute exactly
  // as in #930/#950.
  const onWallClockExpired = (): void => {
    if (deferWallClock && probed && now() - lastProgressAt <= ACTIVE_WINDOW_MS) {
      wallClockTimer = setTimeout(onWallClockExpired, ACTIVE_WINDOW_MS)
      return
    }
    // A late wall-clock timer must not overwrite an abort cause
    // already recorded by the idle watchdog or a parent cancellation.
    if (watchdog.abortCause === null) {
      watchdog.abortCause = "timeout"
    }
    watchdog.linkedAbort.abort(new Error("invoke_agent run timed out"))
    abortChild()
  }
  let wallClockTimer: ReturnType<typeof setTimeout> | undefined

  // Activity probe (design D2): a changed subtree fingerprint is progress
  // for the idle watchdog, and the same probe folds the compaction
  // accounting the storm detector consumes (DELEG-FR-002). A failed probe
  // neither resets nor advances the idle clock, so only a successful,
  // unchanged sample can end the run. The storm detector is always armed,
  // so the probe runs even when the idle watchdog is disabled.
  // `settled` flips as soon as the child's run ends (v1: prompt returned;
  // v2: wait returned), so a probe still in flight when the run ends can
  // never abort a finished child or relabel its result.
  let sampling = false
  const sample = async (): Promise<void> => {
    if (watchdog.settled || sampling || watchdog.childID === null || watchdog.abortCause !== null) {
      return
    }
    sampling = true
    try {
      const activity = await probeSubtreeActivity(deps.probeClient, watchdog.childID, deps.directory, watchdog.linkedAbort.signal)
      if (activity === null || watchdog.settled || watchdog.abortCause !== null) {
        return
      }
      probed = true
      pendingQuestion = activity.pendingQuestion
      runningTools = activity.runningTools
      // Compaction-storm detector (DELEG-FR-002, design D2): one counted
      // session with N consecutive compaction markers and no intervening
      // substantive progress — reads and failed non-read calls never reset
      // the accounting — aborts the child well before wall-clock
      // exhaustion. The signal is the highest per-session run, never a
      // subtree sum, so parallel read-heavy siblings each below the
      // threshold cannot abort the delegation (issue #1125). Checked
      // before the idle logic so a storm is diagnosed as a storm, not a
      // generic stall.
      if (activity.maxSessionCompactionsSinceProgress >= stormThreshold) {
        stormCompactions = activity.maxSessionCompactionsSinceProgress
        stormSessionID = activity.stormSessionID
        watchdog.abortCause = "storm"
        watchdog.linkedAbort.abort(new Error("invoke_agent run hit the compaction-storm threshold"))
        abortChild()
        return
      }
      const at = now()
      if (activity.fingerprint !== lastFingerprint) {
        lastFingerprint = activity.fingerprint
        lastProgressAt = at
        lastFingerprintChangeAt = at
        return
      }
      const deferralExpired = idleDeferralExpired(activity.runningTools, idleMilliseconds, lastFingerprintChangeAt, at)
      // DT-FR-013: a running tool part counts as activity for the
      // envelope's progress fields even with an unchanged fingerprint,
      // within the DT-FR-014 deferral bound (deferral only ever holds
      // while a tool runs), so last_progress_ms_ago stays at the
      // polling interval while a quiet long tool call is deferred.
      if (!deferralExpired) {
        lastProgressAt = at
      }
      // Idle abort (DT-FR-002/DT-FR-014): no fingerprint change for the
      // idle window AND the running-tool deferral bound expired. A true
      // stall between tool calls has no running parts and defers
      // nothing; a quiet long tool call holds idle until its deferral
      // bound (earliest observable deadline + grace, else the fixed cap
      // from the last fingerprint change). Wall clock remains the
      // absolute backstop either way.
      if (idleMilliseconds !== undefined && at - lastFingerprintChangeAt >= idleMilliseconds && deferralExpired) {
        watchdog.abortCause = "idle"
        watchdog.linkedAbort.abort(new Error("invoke_agent run made no progress"))
        abortChild()
      }
    } finally {
      sampling = false
    }
  }
  let probePoll: ReturnType<typeof setInterval> | undefined
  let armed = false

  function arm(): void {
    if (armed) {
      return
    }
    armed = true
    wallClockTimer = setTimeout(onWallClockExpired, effectiveMilliseconds)
    probePoll = setInterval(() => void sample(), deps.idlePollMilliseconds ?? DEFAULT_IDLE_POLL_MS)
    if (deps.parentAbort.aborted) {
      cancelFromParent()
    } else {
      deps.parentAbort.addEventListener("abort", cancelFromParent, { once: true })
    }
  }

  function markSettled(): void {
    watchdog.settled = true
    if (wallClockTimer !== undefined) {
      clearTimeout(wallClockTimer)
      wallClockTimer = undefined
    }
  }

  async function dispose(): Promise<void> {
    watchdog.settled = true
    if (wallClockTimer !== undefined) {
      clearTimeout(wallClockTimer)
      wallClockTimer = undefined
    }
    if (probePoll !== undefined) {
      clearInterval(probePoll)
      probePoll = undefined
    }
    deps.parentAbort.removeEventListener("abort", cancelFromParent)
    const id = watchdog.childID
    if (id !== null) {
      unregisterDeadline(id)
      unregisterProbeState(id)
    }
    watchdog.childID = null
    await cleanupAbort
  }

  watchdog.arm = arm
  watchdog.markSettled = markSettled

  return watchdog
}
