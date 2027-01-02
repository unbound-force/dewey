import { type PluginInput } from "@opencode-ai/plugin"
import { z } from "zod"

import {
  clampToBudget,
  classifySyntheticText,
  probeSubtreeActivity,
  registerDeadline,
  registeredProbeCounters,
  resolveIdleApplicability,
  resolveInheritedBudget,
  type ActivitySample,
  type BudgetClamp,
  type ProbeClient,
  type SyntheticTextKind,
} from "./delegation-budget.js"
import { createExecutorWatchdog, type TimeoutDetails, type TimeoutKind } from "./executor-watchdog.js"
export type { TimeoutDetails, TimeoutKind, PerTaskResumeHint } from "./executor-watchdog.js"
import { normalizeStormThreshold } from "./model-matrix.js"
import { type DerivedPerTaskTimeout, type PerTaskTimeoutProvenanceRecord } from "./run-timeout.js"

// ── Constants ────────────────────────────────────────────────

export const MAX_ERROR_LENGTH = 4_096
/**
 * Maximum length of final-message text preserved in a final-text guard
 * error (compaction-storm design D3, DELEG-FR-003). The excerpt exists
 * only to debug the matched wrapper structure: it is sliced from the
 * final message text alone -- never the cached prefix or earlier context
 * that preceded the final message -- and the guard failures route the
 * whole error through sanitizeInvocationError, so neither secrets nor
 * prefix content ride the preserved text. The bound keeps a
 * preamble-plus-excerpt error message inside MAX_ERROR_LENGTH.
 */
export const MAX_PRESERVED_FINAL_TEXT_LENGTH = 2_048
export { CLEANUP_ABORT_TIMEOUT_MS } from "./executor-watchdog.js"
export const DEFAULT_TIMEOUT_MILLISECONDS = 600_000
/**
 * Wall-clock timeout ceiling shared by invoke_agent and every
 * prompt-only delegation path (uf_delegate_command derives its
 * MAX_PROMPT_DELEGATION_TIMEOUT_MS from this value). Single
 * source of truth so the executor schema and the delegation
 * bound cannot drift apart.
 */
export const MAX_TIMEOUT_MILLISECONDS = 1_800_000
export const MAX_INLINE_PROMPT_BYTES = 128 * 1024
export const MAX_PROMPT_FILE_BYTES = 4 * 1024 * 1024

// ── Shared Zod schemas ──────────────────────────────────────

export const PromptSchema = z
  .string()
  .refine((value) => Buffer.byteLength(value, "utf8") <= MAX_INLINE_PROMPT_BYTES, "prompt exceeds 128 KiB UTF-8")
export const PromptFileSchema = z.string().max(1024)
export const TimeoutSchema = z.number().int().positive().max(MAX_TIMEOUT_MILLISECONDS)
export const VariantSchema = z.string().max(64).regex(/^[A-Za-z0-9][A-Za-z0-9._-]{0,63}$/)

// ── Type derivations from the OpenCode plugin client ─────────

type PromptOptions = Parameters<PluginInput["client"]["session"]["prompt"]>[0]
type PromptResponse = Awaited<ReturnType<PluginInput["client"]["session"]["prompt"]>>
type PromptPart = NonNullable<PromptResponse["data"]>["parts"][number]

type PromptBodyWithVariant = NonNullable<PromptOptions["body"]> & {
  variant?: string
}

type CurrentMessageResponse = Awaited<ReturnType<PluginInput["client"]["session"]["message"]>>
type CurrentMessageInfo = NonNullable<CurrentMessageResponse["data"]>["info"]
type CurrentAssistant = Extract<CurrentMessageInfo, { role: "assistant" }>
type CurrentAssistantWithVariant<T> = T & {
  variant?: string
}

// ── Exported types ───────────────────────────────────────────

export interface ModelIdentity {
  readonly providerID: string
  readonly modelID: string
  readonly combined: string
}

/** Token counts reported by OpenCode step-finish response parts. */
export interface InvocationTokens {
  readonly input: number
  readonly output: number
}

/** Nullable invocation usage assembled only from reported step-finish parts. */
export interface InvocationUsage {
  readonly cost_usd: number | null
  readonly tokens: InvocationTokens | null
}

/** Sanitized failure details for one invoke_agent run. */
export interface InvocationError {
  readonly code: string
  readonly message: string
  readonly retryable: boolean
}

/** Request, host-resolution, and child-report provenance for one invocation. */
export interface InvocationProvenance {
  readonly agent: string
  readonly requested_model: string | null
  readonly requested_variant: string | null
  readonly resolved_parent_model: string | null
  readonly resolved_parent_variant: string | null
  readonly reported_child_model: string | null
  readonly model_mismatch: boolean
  readonly read_only: boolean
}



/**
 * Executor-owned bounded-retry provenance
 * (per-task-delegation-budgets PTB-FR-003, DE-005): present when the
 * per-task executor re-issued a retryable timeout termination instead
 * of returning it to the caller. The record proves the single bound
 * retry happened and whether its prompt carried concrete relayed
 * resume state, so a retried failure returned to the caller is final
 * for that termination kind. Absent when no retry ran and for every
 * non-per-task caller.
 */
export interface PerTaskRetryRecord {
  /** Timeout kind that ended the first attempt. */
  readonly first_attempt_kind: TimeoutKind
  /**
   * True when the retry prompt carried concrete relayed state — the
   * first attempt's resume hint, or a readable fresh capture's
   * completed-task anchor when the hint was unreadable. False when it
   * degraded to directing the child to the tasks.md checkboxes itself.
   */
  readonly resume_relayed: boolean
}


/**
 * Durable resume state carried by `context_thrash` failures (compaction-storm
 * design D2, DELEG-FR-002). Reuses the DelegateResumeState envelope pattern
 * (DT-FR-004) at the executor seam: what the executor durably knows about
 * the aborted run — where the child ran, which agent it was, and the
 * checkpoint step the caller asked it to record (still pending, because the
 * run aborted before recording it). The command-keyed resume state
 * (`command`, `key`, `completed_steps`) is threaded separately by
 * `uf_delegate_command` for command-path delegations.
 */
export interface InvocationResumeState {
  /** Absolute project directory the child session ran in. */
  readonly project_path: string
  /** Manifest-declared agent name the child ran as. */
  readonly agent_name: string
  /** Checkpoint step the run was asked to record; null when none applied. */
  readonly pending_checkpoint_step: string | null
}

/** Observable result from exactly one policy-free agent invocation. */
export interface InvokeAgentResult {
  readonly status: "success" | "failed" | "cancelled"
  readonly text: string
  readonly usage: InvocationUsage | null
  readonly error: InvocationError | null
  readonly provenance: InvocationProvenance
  /** Child session ID created by the executor (absent on early validation failures). */
  readonly childSessionID?: string
  /**
   * Limit details, present only when a timeout, storm, or exhausted budget
   * ended or reclassified the run (the final-text guard's context_thrash
   * reclassification reuses the storm shape, DELEG-FR-003).
   */
  readonly timeout?: TimeoutDetails
  /**
   * Durable resume state, present only on context_thrash failures -- the
   * storm abort (DELEG-FR-002) and the final-text guard reclassification
   * at or above the storm threshold (DELEG-FR-003).
   */
  readonly resume?: InvocationResumeState
  /**
   * Per-task timeout derivation provenance
   * (per-task-delegation-budgets D1, PTB-FR-001): every derivation
   * input, the unclamped derived value, the ceiling, and the clamp
   * outcome. Present on every result the per-task delegation executor
   * returns — success or failure — so the effective wall clock stays
   * observable per RD-FR-009 / RD-FR-030. Absent for every
   * non-per-task caller.
   */
  readonly timeout_provenance?: PerTaskTimeoutProvenanceRecord
  /**
   * Remaining budgeted-ancestor budget in milliseconds
   * (per-task-delegation-budgets PTB-FR-004): the ancestor deadline
   * minus the clock at result-assembly time, floored at zero. Present
   * only when a budgeted ancestor framed the run — success, failure,
   * or budget_exhausted — so the caller can thread the remaining
   * budget into its phase checkpoint. Absent for unbudgeted runs.
   */
  readonly remaining_ms?: number
  /**
   * Executor-owned bounded-retry provenance (PTB-FR-003, DE-005):
   * present when the per-task executor re-issued a retryable timeout
   * termination once with the resume context tool-rendered into the
   * retry prompt — on success (the retry finished the task) and on the
   * returned failure alike. A failure carrying this record already
   * consumed the bound, so it is final for that termination kind;
   * non-retryable terminations (e.g. budget_exhausted) never carry it.
   */
  readonly retry?: PerTaskRetryRecord
  /**
   * Finish reason reported by the child's final step-finish part, null
   * when unreported. Present on success results so dispatch can apply
   * length policy to non-empty (truncated) runs (RD-FR-060).
   */
  readonly finish_reason?: string | null
  /**
   * Name of the child's message error (for example
   * `MessageAbortedError`), present only on `child_message_error`
   * failures (delegate-abort-recovery D2, DAR-FR-002). The executor's
   * own `retryable` value is unchanged; callers that can read durable
   * state decide whether the abort is resumable.
   */
  readonly message_error_name?: string
}

/** Injected dependencies for the shared executor's child session lifecycle. */
export interface ExecutorDependencies {
  readonly client: PluginInput["client"]
  readonly sessionID: string
  readonly directory: string
  readonly parentAbort: AbortSignal
  readonly timeoutMilliseconds: number
  /**
   * Idle (no-progress) window; when set, the child's session subtree is
   * probed for activity and the run aborts with idle_timeout once no
   * change has been observed for this long (design D2).
   */
  readonly idleTimeoutMilliseconds?: number
  /** Activity probe interval (default DEFAULT_IDLE_POLL_MS). */
  readonly idlePollMilliseconds?: number
  /**
   * Compaction-storm threshold (DELEG-FR-002, design D2): consecutive
   * compaction events with no intervening substantive progress that abort
   * the child with `context_thrash`. The detector is always armed — an
   * absent value runs the documented default, and an invalid injected
   * value normalizes to it, so a bad value can neither disable the
   * detector nor abort instantly.
   */
  readonly stormThreshold?: number
  /**
   * Checkpoint step the caller asked this run to record (design D2),
   * threaded into the context_thrash resume envelope; absent when the
   * delegation records no checkpoint.
   */
  readonly checkpointStep?: string
  /**
   * Per-task wall-clock deferral (per-task-delegation-budgets D2,
   * PTB-FR-002): when armed, an expired wall clock holds while the
   * child is progressing (activity within ACTIVE_WINDOW_MS,
   * including running tool parts inside their DT-FR-014 deferral
   * bound) and re-arms each activity window, aborting once activity
   * stops; the idle watchdog stays the primary stall signal and the
   * inherited budget the absolute backstop. Armed only for per-task
   * children of a budgeted ancestor carrying an idle window; every
   * other caller keeps the absolute wall clock from #930/#950.
   */
  readonly deferWallClockWhileActive?: boolean
  /** Clock seam for budget and idle arithmetic (default Date.now). */
  readonly now?: () => number
}

/**
 * Attempt-scoped executor dependencies: every ExecutorDependencies field
 * except the v1 client. The per-task wrapper derives these per attempt
 * (timeout, idle window, checkpoint step, wall-clock deferral) and hands
 * them to the attempt seam, so a client-major adapter (v2) can run the
 * same per-task lifecycle through its own executor without this module
 * importing it — agent-executor-v2.ts imports this one, and the reverse
 * import would create a cycle.
 */
export type AttemptDeps = Omit<ExecutorDependencies, "client">

/**
 * One child-session attempt executed by the per-task wrapper: the tail
 * of executeAgentSession. The v1 default runs the shared v1 executor; a
 * v2 adapter binds the same contract through executeAgentSessionV2 via
 * this seam.
 */
export type AttemptRunner = (
  deps: AttemptDeps,
  agent: string,
  promptText: string,
  model: ModelIdentity,
  variant: string | undefined,
  read_only: boolean,
  provenance: InvocationProvenance,
) => Promise<InvokeAgentResult>

/**
 * Dependencies for the per-task delegation wrapper. The v1 branch is the
 * existing ExecutorDependencies (client required, attempt seam optional
 * and unused); the v2 branch substitutes the structural probe client
 * used for budget resolution plus an attempt seam bound to the v2
 * executor. Narrowing on `runAttempt !== undefined` selects the branch.
 */
export type PerTaskDelegationDependencies =
  | (ExecutorDependencies & {
      readonly probeClient?: ProbeClient
      readonly runAttempt?: undefined
    })
  | (Omit<ExecutorDependencies, "client"> & {
      readonly client?: undefined
      readonly probeClient: ProbeClient
      readonly runAttempt: AttemptRunner
    })

/** Context required for host model resolution via parent session introspection. */
export interface HostResolutionContext {
  readonly client: PluginInput["client"]
  readonly sessionID: string
  readonly messageID: string
  readonly directory: string
}

// ── Internal helper types ────────────────────────────────────

interface ResponseErrorLike {
  readonly error?: unknown
  readonly response?: { readonly status: number }
}

// ── Utility functions ────────────────────────────────────────

export function errorText(error: unknown): string {
  if (error instanceof Error) {
    return error.message
  }
  if (typeof error === "string") {
    return error
  }
  try {
    return JSON.stringify(error) ?? "unknown invocation failure"
  } catch {
    return "unknown invocation failure"
  }
}

/**
 * Redacts credentials, bearer values, URL queries, and absolute home paths from an error.
 * @param message Untrusted provider, runtime, or validation error text.
 * @returns A bounded message safe to retain in invocation provenance.
 */
export function sanitizeInvocationError(message: string): string {
  return redactInvocationText(message).slice(0, MAX_ERROR_LENGTH)
}

/**
 * Redacts credentials, bearer values, URL queries, and absolute home
 * paths without bounding the length (delegate-abort-recovery D4): the
 * shared redaction behind sanitizeInvocationError, for callers that apply
 * their own bound.
 * @param message Untrusted provider, runtime, or child-session text.
 * @returns The redacted text, unbounded.
 */
export function redactInvocationText(message: string): string {
  return message
    .replace(/\bBearer\s+[^\s,;"']+/gi, "Bearer [REDACTED]")
    .replace(
      /\b(api[-_ ]?key|access[-_ ]?token|refresh[-_ ]?token|token|secret|password|credential)s?\b(\s*[:=]\s*)(?:"[^"]*"|'[^']*'|[^\s,;"']+)/gi,
      "$1$2[REDACTED]",
    )
    .replace(/(https?:\/\/[^\s?#]+)\?[^\s#]*/gi, "$1?[REDACTED]")
    .replace(/(?:\/Users|\/home)\/[^/\s]+(?:\/[^\s,;:"']*)?/g, "~/[REDACTED]")
    .replace(/[A-Za-z]:\\+Users\\+[^\\\s]+(?:\\+[^\s,;:"']*)?/g, "~\\[REDACTED]")
}

export function responseFailure(label: string, response: ResponseErrorLike): string {
  const error = response.error
  const status = response.response?.status
  // Treat empty objects as absent so the HTTP status (if available) takes precedence.
  const hasError =
    error !== undefined &&
    error !== null &&
    (typeof error !== "object" || Object.keys(error as Record<string, unknown>).length > 0)
  const detail = hasError ? error : (status !== undefined ? `HTTP ${status}` : "missing response data")
  return sanitizeInvocationError(`${label}: ${errorText(detail)}`)
}

export function directModelIdentity(model: string): ModelIdentity {
  const separator = model.indexOf("/")
  return {
    providerID: model.slice(0, separator),
    modelID: model.slice(separator + 1),
    combined: model,
  }
}

export function reportedModel(providerID: string, modelID: string): string | null {
  return providerID.length > 0 && modelID.length > 0 ? `${providerID}/${modelID}` : null
}

export function failedResult(
  provenance: InvocationProvenance,
  code: string,
  message: string,
  retryable: boolean,
  status: "failed" | "cancelled" = "failed",
  text = "",
  usage: InvocationUsage | null = null,
): InvokeAgentResult {
  return {
    status,
    text,
    usage,
    error: { code, message: sanitizeInvocationError(message), retryable },
    provenance,
  }
}

export function invocationUsage(parts: readonly PromptPart[]): InvocationUsage | null {
  const finishes = parts.filter(
    (part): part is Extract<PromptPart, { type: "step-finish" }> => part.type === "step-finish",
  )
  if (finishes.length === 0) {
    return null
  }
  return finishes.reduce<InvocationUsage>(
    (usage, finish) => ({
      cost_usd: (usage.cost_usd ?? 0) + finish.cost,
      tokens: {
        input: (usage.tokens?.input ?? 0) + finish.tokens.input,
        output: (usage.tokens?.output ?? 0) + finish.tokens.output,
      },
    }),
    { cost_usd: 0, tokens: { input: 0, output: 0 } },
  )
}

export function responseText(parts: readonly PromptPart[]): string {
  return parts
    .filter(
      (part): part is Extract<PromptPart, { type: "text" }> => part.type === "text" && part.ignored !== true,
    )
    .map((part) => part.text)
    .join("\n\n")
    .trim()
}

/** Debugging name of the matched synthetic wrapper shape (design D3). */
export function syntheticTextName(kind: SyntheticTextKind): string {
  return kind === "compaction-summary" ? "compaction-summary wrapper" : "synthetic continuation prompt"
}

/**
 * Session attribution for `context_thrash` messages (compaction-storm design
 * D3, DELEG-FR-002): names the session holding the highest per-session run
 * of consecutive compactions. The fold pairs every positive maximum with
 * its holding session and the normalized threshold is at least 2, so a
 * threshold-meeting accounting always names a session; the null arm is a
 * defensive fallback for the nullable sample field, not a reachable state.
 */
export function stormSessionClause(sessionID: string | null): string {
  return sessionID === null ? "in an unidentified session" : `in session ${sessionID}`
}

/**
 * Finish reason from the child's final step-finish part, null when no
 * step-finish part reported one. The last part wins because a
 * multi-step run reports one finish per step and only the final part
 * states how the stream terminated (e.g. "length"). The SDK declares
 * `reason` required, but provider and SDK variance can omit it at
 * runtime; a missing, empty, or non-string reason is unreported
 * (null), never a crash.
 *
 * @param parts Response parts from the child's final prompt result.
 * @returns The reported finish reason, or null when unreported.
 */
export function responseFinishReason(parts: readonly PromptPart[]): string | null {
  const finishes = parts.filter(
    (part): part is Extract<PromptPart, { type: "step-finish" }> => part.type === "step-finish",
  )
  if (finishes.length === 0) {
    return null
  }
  const reason: unknown = finishes[finishes.length - 1].reason
  return typeof reason === "string" && reason.length > 0 ? reason : null
}

export function validateTimeout(timeoutMilliseconds: number): void {
  if (!Number.isSafeInteger(timeoutMilliseconds) || timeoutMilliseconds <= 0 || timeoutMilliseconds > MAX_TIMEOUT_MILLISECONDS) {
    throw new Error("invoke_agent timeout must be a positive integer no greater than 1800000 milliseconds")
  }
}

/**
 * Raised when host model resolution fails for a structural reason that
 * retrying cannot fix (wrong message role, missing identity, invalid
 * variant). Carries a remediation string naming how to fix the cause.
 * Transient failures (API errors reading the parent message) remain
 * plain `Error`s so callers can keep them retryable.
 */
export class StructuralHostModelError extends Error {
  readonly remediation: string

  constructor(message: string, remediation: string) {
    super(message)
    this.name = "StructuralHostModelError"
    this.remediation = remediation
  }
}

/**
 * Introspects the parent session's current assistant message to resolve
 * the active host model identity and variant.
 *
 * The variant is optional: when the provider does not populate a variant
 * field on the assistant message, resolution succeeds with
 * `variant: undefined` and the child session is spawned without a variant
 * override. A present-but-invalid variant still fails.
 *
 * @param context Client and session context for the introspection call.
 * @param signal Abort signal for cancellation.
 * @returns Resolved model identity and variant (or undefined when the
 *   host assistant message carries no variant) from the host session.
 * @throws {StructuralHostModelError} When the parent message is not an
 *   assistant message, the model identity cannot be extracted, or the
 *   variant is present but invalid — structural causes retrying cannot fix.
 * @throws When the parent message is unavailable (transient API failure).
 */
export async function resolveHostModel(
  context: HostResolutionContext,
  signal: AbortSignal,
): Promise<{ readonly identity: ModelIdentity; readonly variant: string | undefined }> {
  const response = await context.client.session.message({
    path: { id: context.sessionID, messageID: context.messageID },
    query: { directory: context.directory },
    signal,
  })
  if (response.data === undefined) {
    throw new Error(responseFailure("current assistant message is unavailable", response))
  }
  if (response.data.info.role !== "assistant") {
    throw new StructuralHostModelError(
      "current message is not an assistant message",
      "re-invoke the command so host introspection reads the current assistant turn",
    )
  }

  const assistant = response.data.info as CurrentAssistantWithVariant<CurrentAssistant>
  const combined = reportedModel(assistant.providerID, assistant.modelID)
  if (combined === null || combined.length > 256) {
    throw new StructuralHostModelError(
      "current assistant model identity is unavailable",
      "run the command from a provider that reports the active model identity",
    )
  }
  const parsed = assistant.variant === undefined ? undefined : VariantSchema.safeParse(assistant.variant)
  if (parsed !== undefined && !parsed.success) {
    throw new StructuralHostModelError(
      "current assistant active variant is invalid",
      "run the command from a provider whose active variant is a valid slug",
    )
  }
  return {
    identity: { providerID: assistant.providerID, modelID: assistant.modelID, combined },
    variant: parsed?.data,
  }
}

// ── Shared executor ──────────────────────────────────────────

/**
 * Executes one child agent session with full lifecycle management.
 *
 * Owns: abort controller setup, child session create/prompt,
 * response parsing (text, usage, finish reason, mismatch), the
 * empty-final-response guard (RD-FR-059: trimmed-empty final text
 * fails as retryable child_empty_response), timeout, cancellation,
 * and cleanup, plus the delegation-timeout-budgets limits: the wall
 * clock is clamped to any inherited parent budget (D1), the child's
 * deadline — carrying the run's idle window for nested per-task
 * inheritance (per-task-delegation-budgets D2) — is registered for
 * nested runs, the optional idle watchdog
 * aborts a child whose session subtree stops changing (D2) -- deferred
 * while any tool part is running, within the DT-FR-014 bound (the
 * earliest observable tool deadline plus grace, else the fixed
 * IDLE_DEFERRAL_CAP_MS from the last fingerprint change), with the
 * wall clock as the absolute backstop -- except in per-task
 * deferral mode (deferWallClockWhileActive, per-task-delegation-
 * budgets D2/PTB-FR-002), where an expired wall clock holds while
 * the child is progressing and re-arms each activity window --
 * and limit-ended results
 * carry `timeout` details (D4) including the validated running_tool
 * (DT-FR-015). Also owns the
 * compaction-storm detector (compaction-storm design D2, DELEG-FR-002):
 * the always-armed activity probe aborts a child once one counted session
 * in its subtree accrues the configured number of consecutive compactions
 * without substantive progress (sibling sessions never sum, and
 * executor-managed descendants carry their own detectors), returning a
 * retryable `context_thrash` failure with a resume envelope that names
 * the storming session. And owns the final-text success guard
 * (compaction-storm design D3, DELEG-FR-003): a child whose final
 * message text structurally matches a compaction-summary wrapper or
 * the synthetic continuation prompt is reclassified from success to a
 * retryable `context_thrash` (storm threshold met, naming the storming
 * session) or `synthetic_final_text` failure that preserves sanitized
 * final text.
 * Does NOT own: input validation, manifest checking,
 * model resolution, host introspection, or prompt file reading.
 *
 * @param deps Injected client, session context, and timeout boundary.
 * @param agent Manifest-declared divisor-* review agent name.
 * @param promptText Resolved prompt text to deliver to the child session.
 * @param model Resolved model identity for the child session.
 * @param variant Optional runtime variant for the child session.
 * @param read_only Invocation provenance flag (default true).
 * @param provenance Initial provenance populated by the caller.
 * @returns Observable result with status, text, usage, error, provenance,
 *   and the finish reason on success results.
 */
export async function executeAgentSession(
  deps: ExecutorDependencies,
  agent: string,
  promptText: string,
  model: ModelIdentity,
  variant: string | undefined,
  read_only: boolean,
  provenance: InvocationProvenance,
): Promise<InvokeAgentResult> {
  const watchdog = await createExecutorWatchdog({
    probeClient: deps.client,
    sessionID: deps.sessionID,
    directory: deps.directory,
    parentAbort: deps.parentAbort,
    timeoutMilliseconds: deps.timeoutMilliseconds,
    idleTimeoutMilliseconds: deps.idleTimeoutMilliseconds,
    idlePollMilliseconds: deps.idlePollMilliseconds,
    deferWallClockWhileActive: deps.deferWallClockWhileActive,
    stormThreshold: deps.stormThreshold,
    now: deps.now,
    interruptChild: async (id, signal) => {
      await deps.client.session.abort({
        path: { id },
        query: { directory: deps.directory },
        signal,
      })
    },
  })

  if (watchdog.budget.exhausted) {
    return budgetExhaustedResult(provenance, watchdog.budget, watchdog.timeoutDetails)
  }

  watchdog.arm()
  const linkedAbort = watchdog.linkedAbort
  let childID: string | null = null

  /** Attach childSessionID to any result returned after session creation. */
  const withChild = (result: InvokeAgentResult): InvokeAgentResult =>
    childID !== null ? { ...result, childSessionID: childID } : result

  try {
    const created = await deps.client.session.create({
      body: {
        parentID: deps.sessionID,
        title: `${agent} @ ${model.combined}${variant === undefined ? "" : ` (${variant})`}`,
      },
      query: { directory: deps.directory },
      signal: linkedAbort.signal,
    })
    childID = created.data?.id ?? null
    if (childID === null) {
      return failedResult(provenance, "child_create_failed", responseFailure("create child session", created), true)
    }
    watchdog.childID = childID
    // Nested runs inside this child inherit its absolute deadline (D1)
    // and, when this run carries an idle watchdog, its idle window
    // (per-task-delegation-budgets D2): the registry entry is the one
    // place a nested per-task call resolves both from.
    registerDeadline(childID, watchdog.startedAt + watchdog.effectiveMilliseconds, deps.idleTimeoutMilliseconds)
    if (linkedAbort.signal.aborted) {
      watchdog.abortChild()
      throw linkedAbort.signal.reason
    }

    const body: PromptBodyWithVariant = {
      agent,
      model: { providerID: model.providerID, modelID: model.modelID },
      ...(variant === undefined ? {} : { variant }),
      parts: [{ type: "text", text: promptText }],
    }
    const prompted = await deps.client.session.prompt({
      path: { id: childID },
      query: { directory: deps.directory },
      body,
      signal: linkedAbort.signal,
    })
    watchdog.markSettled()
    // Reclassify abort-driven empty responses as cancellation, not prompt failure.
    if (linkedAbort.signal.aborted) {
      throw linkedAbort.signal.reason
    }
    if (prompted.data === undefined) {
      return withChild(failedResult(provenance, "child_prompt_failed", responseFailure("prompt child session", prompted), true))
    }

    const childModel = reportedModel(prompted.data.info.providerID, prompted.data.info.modelID)
    const mismatch = childModel !== model.combined
    provenance = { ...provenance, reported_child_model: childModel, model_mismatch: mismatch }
    const text = responseText(prompted.data.parts)
    const usage = invocationUsage(prompted.data.parts)
    const finishReason = responseFinishReason(prompted.data.parts)

    if (prompted.data.info.error !== undefined) {
      return withChild({
        ...failedResult(
          provenance,
          "child_message_error",
          errorText(prompted.data.info.error),
          "isRetryable" in prompted.data.info.error.data
            ? prompted.data.info.error.data.isRetryable
            : prompted.data.info.error.name !== "MessageAbortedError",
          "failed",
          text,
          usage,
        ),
        message_error_name: prompted.data.info.error.name,
      })
    }
    // Fail-closed guard (RD-FR-059, design D1): a child whose final text is
    // empty after trimming did not complete its response — including the
    // length-terminated case, whose finish reason is preserved in the error
    // message for diagnostics. The guard sits after the info.error
    // classification so session aborts keep their child_message_error
    // signature (trigger disjointness with RD-FR-026) and before the
    // model-mismatch check, per design D1.
    if (text.trim().length === 0) {
      const reasonDetail = finishReason === null ? "" : ` (finish reason: ${finishReason})`
      return withChild(
        failedResult(
          provenance,
          "child_empty_response",
          `child returned no final text${reasonDetail}; model=${childModel ?? model.combined}`,
          true,
          "failed",
          text,
          usage,
        ),
      )
    }
    if (mismatch) {
      return withChild(
        failedResult(
          provenance,
          "model_mismatch",
          `child reported ${childModel ?? "an unavailable model"}; expected ${model.combined}`,
          false,
          "failed",
          text,
          usage,
        ),
      )
    }

    // Final-text success guard (compaction-storm design D3, DELEG-FR-003):
    // a child whose final message is a compaction summary or the synthetic
    // continuation prompt is not a real completion, so it MUST NOT map to
    // success. Classification is structural (classifySyntheticText:
    // anchored, case-insensitive, length-bounded wrappers), so legitimate
    // prose that merely mentions compaction stays success. On a match, one
    // final activity probe folds the subtree's end state -- markers the
    // interval probes had not yet sampled, including the final message
    // itself when it is structurally a marker -- so the failure code
    // reflects whether the storm threshold was actually met in one counted
    // session, naming that session; when that probe cannot run, the
    // accounting the interval probes already folded is the best available
    // answer.
    const syntheticResult = await shapeSyntheticFinalText({
      probeFinal: () => probeSubtreeActivity(deps.client, childID as string, deps.directory, linkedAbort.signal),
      childID,
      text,
      usage,
      provenance,
      directory: deps.directory,
      agent,
      stormThreshold: deps.stormThreshold,
      checkpointStep: deps.checkpointStep,
      timeoutDetails: watchdog.timeoutDetails,
      withChild,
    })
    if (syntheticResult !== null) {
      return syntheticResult
    }

    return withChild({ status: "success", text, usage, error: null, provenance, finish_reason: finishReason })
  } catch (error: unknown) {
    return shapeAbortCauseResult({
      abortCause: watchdog.abortCause,
      idleTimeoutMilliseconds: deps.idleTimeoutMilliseconds,
      stormCompactions: watchdog.stormCompactions,
      stormSessionID: watchdog.stormSessionID,
      stormThreshold: deps.stormThreshold,
      provenance,
      directory: deps.directory,
      agent,
      checkpointStep: deps.checkpointStep,
      timeoutDetails: watchdog.timeoutDetails,
      withChild,
      error,
    })
  } finally {
    // Tear the watchdog down: stops the probe and the wall clock,
    // unregisters the child deadline and drops its probe accounting.
    await watchdog.dispose()
  }
}

// ── Per-task delegation executor (per-task-delegation-budgets) ─

/**
 * Seams capturing the advisory resume state (design D3, PTB-FR-003).
 * Both return repository-relative identifiers and null when the state
 * is unreadable, which fails the hint closed. Production
 * implementations live in the plugin layer (worktree diff or session
 * file tracking; tasks.md checkbox state under the parse_tasks
 * grammar); the executor only diffs what they report, so no new I/O
 * or filesystem watcher enters the lib (Constitution IV/V).
 */
export interface PerTaskResumeCapture {
  /**
   * Captures the repository-relative paths currently modified in the
   * worktree, or null when unreadable.
   *
   * @returns The modified paths, or null when the state is unreadable.
   */
  readonly captureModifiedFiles: () => Promise<readonly string[] | null>
  /**
   * Captures the task identifiers currently marked complete in
   * tasks.md, or null when unreadable.
   *
   * @returns The completed task identifiers, or null when unreadable.
   */
  readonly captureCompletedTasks: () => Promise<readonly string[] | null>
}

/**
 * Context identifying one per-task /uf.unleash implementation
 * delegation (design D2/D3, PTB-FR-001..003): the tasks.md phase the
 * task belongs to, the checkpoint step the caller asked the run to
 * record, the derived (or explicit) timeout with its provenance, the
 * idle fallback for unbudgeted callers, and the optional
 * resume-capture seams.
 */
export interface PerTaskDelegationContext {
  /** 1-based tasks.md phase number of the delegated task. */
  readonly phase: number
  /** Checkpoint step the caller asked the run to record; "implement" marks a resume-eligible per-task delegation. */
  readonly checkpointStep?: string
  /**
   * Derivation outcome from derivePerTaskTimeoutMs (PTB-FR-001). Its
   * effectiveMs is the requested wall clock and its provenance record
   * rides the result verbatim; absent when the caller supplied only
   * an explicit timeoutMilliseconds, which then passes through with
   * source "explicit".
   */
  readonly derivation?: DerivedPerTaskTimeout
  /**
   * Idle window applied only when neither an explicit
   * idleTimeoutMilliseconds nor a budgeted ancestor supplies one: the
   * caller threads its existing delegation default, keeping that
   * default's single source of truth outside this lib and unbudgeted
   * per-task callers behaving exactly as before (PTB-FR-002
   * introduces no new global idle default).
   */
  readonly fallbackIdleMs?: number
  /** Resume-capture seams; absent on call sites that cannot supply them. */
  readonly resumeCapture?: PerTaskResumeCapture
}

/** One fail-closed snapshot of the resume state (design D3). */
interface ResumeSnapshot {
  readonly files: readonly string[]
  readonly tasks: readonly string[]
}

/**
 * Capture one resume snapshot through both seams concurrently. Any
 * throw or null return marks the snapshot unreadable so the hint can
 * fail closed without masking the timeout it annotates.
 *
 * @param capture The resume-capture seams.
 * @returns The snapshot, or null when either side is unreadable.
 */
async function captureResumeSnapshot(capture: PerTaskResumeCapture): Promise<ResumeSnapshot | null> {
  try {
    const [files, tasks] = await Promise.all([capture.captureModifiedFiles(), capture.captureCompletedTasks()])
    if (files === null || tasks === null) {
      return null
    }
    return { files, tasks }
  } catch {
    return null
  }
}

/**
 * Assemble the advisory resume hint by diffing a fresh after-state
 * against the before-state captured at delegation start (PTB-FR-003):
 * the files and tasks newly modified or completed since the
 * delegation started are the child's observable progress. An
 * unreadable snapshot on either side yields null — the executor
 * never synthesizes resume content (fail-closed, per D4 of #950).
 *
 * @param capture The resume-capture seams.
 * @param before The delegation-start snapshot, or null when it was unreadable.
 * @returns The hint, or null when the state is unreadable.
 */
async function assembleResumeHint(
  capture: PerTaskResumeCapture,
  before: ResumeSnapshot | null,
): Promise<PerTaskResumeHint | null> {
  if (before === null) {
    return null
  }
  const after = await captureResumeSnapshot(capture)
  if (after === null) {
    return null
  }
  return {
    files_modified: after.files.filter((path) => !before.files.includes(path)),
    tasks_completed: after.tasks.filter((task) => !before.tasks.includes(task)),
  }
}

/** Whether a timeout kind's termination carries the per-task resume hint (PTB-FR-003). */
function carriesResumeHint(kind: TimeoutKind): boolean {
  return kind === "wall_clock" || kind === "idle" || kind === "budget"
}

/**
 * Render the resume preamble the executor prepends to the one bounded
 * retry's prompt (PTB-FR-003, DE-005): the retry opens by relaying the
 * first attempt's observable progress so the child verifies and
 * continues from durable state instead of re-deriving it — the retry
 * never starts from a blank context by construction.
 *
 * A readable hint relays its files and tasks verbatim. A null
 * (unreadable) hint falls back to a fresh capture for the
 * completed-task anchor, and finally to directing the child to the
 * tasks.md checkbox state itself. The preamble is mechanical prose
 * assembled from already-observable state, never semantic analysis
 * (Constitution V).
 *
 * @param kind Timeout kind that ended the first attempt.
 * @param phase 1-based tasks.md phase number of the delegated task.
 * @param hint The first attempt's resume hint, or null when unreadable.
 * @param capture The resume-capture seams, when the caller supplied them.
 * @returns The preamble text, and whether it carried concrete relayed
 *   state (vs. the checkbox self-read fallback).
 */
async function renderResumePreamble(
  kind: TimeoutKind,
  phase: number,
  hint: PerTaskResumeHint | null,
  capture: PerTaskResumeCapture | undefined,
): Promise<{ preamble: string; relayed: boolean }> {
  // Mechanical article for the kind interpolation (only "idle" takes
  // "an"); the preamble stays fully deterministic.
  const article = kind === "idle" ? "an" : "a"
  if (hint !== null) {
    const files = hint.files_modified.length > 0 ? hint.files_modified.join(", ") : "none"
    const tasks = hint.tasks_completed.length > 0 ? hint.tasks_completed.join(", ") : "none"
    return {
      preamble:
        `This is the single retry of a per-task delegation that ended in ${article} ${kind} timeout; ` +
        "the attempt budget is spent, so continue efficiently.\n\n" +
        `The timed-out attempt already made this durable progress:\n` +
        `- Files modified: ${files}\n` +
        `- Tasks completed: ${tasks}\n\n` +
        "Verify that state against the working tree and tasks.md, continue from it, " +
        "and do not redo completed work.\n\n",
      relayed: true,
    }
  }
  // Fail-closed fallback (D4 of #950): the hint state is unreadable, so
  // try one fresh capture for the completed-task anchor before
  // directing the child to the checkboxes itself.
  if (capture !== undefined) {
    const snapshot = await captureResumeSnapshot(capture)
    if (snapshot !== null) {
      const tasks = snapshot.tasks.length > 0 ? snapshot.tasks.join(", ") : "none"
      return {
        preamble:
          `This is the single retry of a per-task delegation that ended in ${article} ${kind} timeout; ` +
          "the attempt budget is spent, so continue efficiently.\n\n" +
          `The timed-out attempt's diff against its start could not be read, but the ` +
          `tasks.md checkbox state at retry time lists these phase tasks as complete: ${tasks}.\n\n` +
          "Verify that state against tasks.md, treat every [x] checkbox in the phase as " +
          "complete, continue from the first unchecked task, and do not redo completed work.\n\n",
        relayed: true,
      }
    }
  }
  return {
    preamble:
      `This is the single retry of a per-task delegation that ended in ${article} ${kind} timeout; ` +
      "the attempt budget is spent, so continue efficiently.\n\n" +
      `The timed-out attempt's resume state could not be read. Anchor on the tasks.md ` +
      `checkbox state instead: read tasks.md, treat every [x] checkbox in phase ${phase} as ` +
      "complete, continue from the first unchecked task, and do not redo completed work.\n\n",
    relayed: false,
  }
}

/**
 * Executes one per-task /uf.unleash implementation delegation with
 * hierarchical budgeting, inherited idle semantics, derivation
 * provenance, and the advisory resume hint
 * (per-task-delegation-budgets design D2/D3, PTB-FR-001..003,
 * AE-FR-010).
 *
 * Wraps executeAgentSession. Before any child session exists it
 * resolves the inherited budget through the delegation-budget
 * registry (direct hit on the caller's session, else at most 8
 * parent hops), clamps the requested — derived or explicit — wall
 * clock to the ancestor deadline minus the 60 s reserve, and fails
 * fast with a non-retryable budget_exhausted envelope when less than
 * the 30 s minimum remains. It resolves the idle watchdog's
 * applicability (an explicit window wins, else the budgeted
 * ancestor's registered window, else the caller's existing fallback
 * for unbudgeted runs — never a new global default) and arms the
 * wall-clock deferral for per-task children of a budgeted ancestor
 * carrying idle, so a progressing child is not killed by its derived
 * clock while the inherited budget stays the absolute backstop
 * (PTB-FR-002). Every result carries the per-task timeout
 * provenance; wall-clock, idle, and budget terminations additionally
 * carry the advisory resume hint inside the timeout envelope — null
 * when the underlying state is unreadable — for delegations that
 * identify as implement-phase per-task calls (checkpoint_step
 * "implement" plus a positive phase). Other callers of
 * executeAgentSession are untouched.
 *
 * @param deps Injected client (v1) or probe/attempt binding (v2),
 *   session context, and timeout boundary.
 * @param agent Manifest-declared agent name the child runs as.
 * @param promptText Resolved prompt text to deliver to the child session.
 * @param model Resolved model identity for the child session.
 * @param variant Optional runtime variant for the child session.
 * @param read_only Invocation provenance flag.
 * @param provenance Initial provenance populated by the caller.
 * @param perTask Per-task context: phase, checkpoint step, derivation,
 *   idle fallback, and resume-capture seams.
 * @returns Observable result with status, text, usage, error,
 *   provenance, the finish reason on success, per-task timeout
 *   provenance, and the resume hint on timeout terminations.
 */
export async function executePerTaskDelegation(
  deps: PerTaskDelegationDependencies,
  agent: string,
  promptText: string,
  model: ModelIdentity,
  variant: string | undefined,
  read_only: boolean,
  provenance: InvocationProvenance,
  perTask: PerTaskDelegationContext,
): Promise<InvokeAgentResult> {
  const now = deps.now ?? Date.now
  const startedAt = now()
  // Hierarchical budget (D2): resolve the ancestor entry before any
  // child session exists, so the fail-fast below can refuse to spawn
  // and the idle applicability can inherit through the same entry.
  // Budget resolution runs on the v1 client or the adapter's structural
  // probe client (v2): both satisfy delegation-budget's ProbeClient
  // contract, so the inherited-deadline walk is identical on either major.
  const budgetClient = deps.probeClient ?? deps.client
  if (budgetClient === undefined) {
    return failedResult(
      provenance,
      "client_binding_missing",
      "per-task delegation requires a v1 client or a v2 probe client binding",
      false,
    )
  }
  const inherited = await resolveInheritedBudget(budgetClient, deps.sessionID, deps.directory, deps.parentAbort)
  const requestedMs = perTask.derivation?.effectiveMs ?? deps.timeoutMilliseconds
  const budget = clampToBudget(requestedMs, inherited === null ? null : inherited.deadlineMs, startedAt)
  // Idle applicability (D2, PTB-FR-002): an explicit window wins,
  // else the budgeted ancestor's registered window, else the caller's
  // existing fallback — never a new global default.
  const applicability = resolveIdleApplicability(deps.idleTimeoutMilliseconds, inherited)
  const idleMilliseconds = applicability.idleMs ?? perTask.fallbackIdleMs
  // Timeout provenance (D1, PTB-FR-001): the derivation record rides
  // the result verbatim; a call without one passes its explicit
  // request through with source "explicit".
  const timeoutProvenance: PerTaskTimeoutProvenanceRecord =
    perTask.derivation?.provenance ?? { effective_ms: requestedMs, source: "explicit" }
  // Resume applicability (D3, PTB-FR-003): only implement-phase
  // per-task calls (checkpoint_step "implement" plus a positive
  // phase) carry the hint; every other caller is unaffected.
  const resumeEligible = perTask.checkpointStep === "implement" && perTask.phase > 0
  const capture = resumeEligible ? perTask.resumeCapture : undefined
  const before = capture === undefined ? null : await captureResumeSnapshot(capture)

  if (budget.exhausted) {
    const details: TimeoutDetails = {
      kind: "budget",
      effective_ms: budget.effectiveMs,
      requested_ms: requestedMs,
      budget_clamped: budget.clamped,
      idle_timeout_ms: idleMilliseconds ?? null,
      elapsed_ms: now() - startedAt,
      last_progress_ms_ago: null,
      child_active: null,
      pending_question: false,
      running_tool: null,
      storm_session_id: null,
    }
    return {
      ...failedResult(
        provenance,
        "budget_exhausted",
        `parent delegation budget exhausted (${budget.effectiveMs} ms left after the reserve); ` +
          "return to the caller so it can resume from durable state",
        false,
      ),
      timeout: resumeEligible
        ? { ...details, resume: capture === undefined ? null : await assembleResumeHint(capture, before) }
        : details,
      timeout_provenance: timeoutProvenance,
      // PTB-FR-004: budget_exhausted reports what little budget remains
      // (floored at zero) so the caller can record it at its checkpoint.
      // The exhausted branch only fires under a budgeted ancestor, but
      // the guard keeps the narrowing local rather than trusting the
      // clamp contract.
      remaining_ms: inherited === null ? undefined : Math.max(0, inherited.deadlineMs - now()),
    }
  }

  // The shared executor owns the child lifecycle: it re-resolves the
  // same registry entry and re-clamps (its clamp is never looser),
  // registers the child's deadline — carrying the resolved idle
  // window — and unregisters it when the run ends. Both the first
  // attempt and the bounded retry run through this wiring, so they
  // share the inherited budget and idle semantics.
  const attemptOverrides = {
    timeoutMilliseconds: requestedMs,
    idleTimeoutMilliseconds: idleMilliseconds,
    checkpointStep: deps.checkpointStep ?? perTask.checkpointStep,
    deferWallClockWhileActive: inherited !== null && idleMilliseconds !== undefined,
  }
  const runAttempt = (prompt: string): Promise<InvokeAgentResult> => {
    // v2 adapter path: the bound attempt seam receives the same
    // attempt-scoped fields (client excluded) and runs its own executor.
    if (deps.runAttempt !== undefined) {
      return deps.runAttempt({ ...deps, ...attemptOverrides }, agent, prompt, model, variant, read_only, provenance)
    }
    // v1 default: the shared executor over the full dependencies.
    return executeAgentSession({ ...deps, ...attemptOverrides }, agent, prompt, model, variant, read_only, provenance)
  }
  // PTB-FR-004: every result under a budgeted ancestor carries the
  // remaining budget at result time; unbudgeted runs omit the field.
  // Recomputed at each attempt's result-assembly time.
  const decorate = (result: InvokeAgentResult): InvokeAgentResult => ({
    ...result,
    timeout_provenance: timeoutProvenance,
    remaining_ms: inherited === null ? undefined : Math.max(0, inherited.deadlineMs - now()),
  })
  // Attach the advisory resume hint to the final result's timeout
  // envelope (PTB-FR-003): the after-state at result-assembly time
  // diffed against the delegation-start snapshot.
  const finalize = async (result: InvokeAgentResult): Promise<InvokeAgentResult> => {
    if (!resumeEligible || result.timeout === undefined || !carriesResumeHint(result.timeout.kind)) {
      return result
    }
    return {
      ...result,
      timeout: {
        ...result.timeout,
        resume: capture === undefined ? null : await assembleResumeHint(capture, before),
      },
    }
  }

  const first = decorate(await runAttempt(promptText))
  // Executor-owned bounded retry (DE-005, PTB-FR-003): a retryable
  // timeout termination of a resume-eligible per-task delegation is
  // re-issued exactly once, with the resume context tool-rendered into
  // the retry prompt — never a blank-context re-issue, never a second
  // retry. Non-retryable terminations (budget_exhausted), storm
  // terminations and other kinds without a per-task resume hint, and
  // non-timeout failures return to the caller immediately; a failure
  // that carries the retry record already consumed the bound.
  if (
    !resumeEligible ||
    first.timeout === undefined ||
    first.error?.retryable !== true ||
    !carriesResumeHint(first.timeout.kind)
  ) {
    return await finalize(first)
  }
  const hint = capture === undefined ? null : await assembleResumeHint(capture, before)
  const { preamble, relayed } = await renderResumePreamble(first.timeout.kind, perTask.phase, hint, capture)
  const retried = decorate(await runAttempt(preamble + promptText))
  return await finalize({
    ...retried,
    retry: { first_attempt_kind: first.timeout.kind, resume_relayed: relayed },
  })
}

// ── Shared outcome shaping (dual v1/v2 executors) ─────────

/**
 * Budget-exhausted result shared by both executors: a nested run never
 * outlives the deadline its parent child session registered.
 */
export function budgetExhaustedResult(
  provenance: InvocationProvenance,
  budget: BudgetClamp,
  timeoutDetails: (kind: TimeoutKind, stormSession?: string | null) => TimeoutDetails,
): InvokeAgentResult {
  return {
    ...failedResult(
      provenance,
      "budget_exhausted",
      `parent delegation budget exhausted (${budget.effectiveMs} ms left after the reserve); ` +
        "return to the caller so it can resume from durable state",
      false,
    ),
    timeout: timeoutDetails("budget"),
  }
}

export interface SyntheticFinalTextDeps {
  /** Probe the child session's end state (returns null when the probe cannot run). */
  readonly probeFinal: () => Promise<ActivitySample | null>
  /** Child session id for the probe-accounting fallback when probeFinal returns null. */
  readonly childID: string | null
  readonly text: string
  readonly usage: InvocationUsage | null
  readonly provenance: InvocationProvenance
  readonly directory: string
  readonly agent: string
  /** Raw (un-normalized) storm threshold; normalized inside. */
  readonly stormThreshold: number | undefined
  readonly checkpointStep?: string
  readonly timeoutDetails: (kind: TimeoutKind, stormSession?: string | null) => TimeoutDetails
  readonly withChild: (result: InvokeAgentResult) => InvokeAgentResult
}

/**
 * Shared final-text success guard (compaction-storm design D3). A child
 * whose final message is a compaction summary or the synthetic
 * continuation prompt is not a real completion, so it MUST NOT map to
 * success. Returns null when the text is not synthetic (a legitimate
 * completion), so callers fall through to their success result.
 */
export async function shapeSyntheticFinalText(deps: SyntheticFinalTextDeps): Promise<InvokeAgentResult | null> {
  const syntheticKind = classifySyntheticText(deps.text)
  if (syntheticKind === null) {
    return null
  }
  const finalSample = await deps.probeFinal()
  const accounting = finalSample ?? (deps.childID === null ? undefined : registeredProbeCounters(deps.childID))
  const compactions = accounting?.maxSessionCompactionsSinceProgress ?? 0
  const stormSession = accounting?.stormSessionID ?? null
  // The preserved excerpt is the final message text alone -- never the
  // cached prefix or earlier context -- truncated to the documented
  // bound; failedResult routes it through sanitizeInvocationError so
  // secrets and home paths are redacted before it reaches the error.
  const preserved = deps.text.slice(0, MAX_PRESERVED_FINAL_TEXT_LENGTH)
  const structure = syntheticTextName(syntheticKind)
  const threshold = normalizeStormThreshold(deps.stormThreshold)
  if (compactions >= threshold) {
    return deps.withChild({
      ...failedResult(
        deps.provenance,
        "context_thrash",
        `invoke_agent final text structurally matches a ${structure} and the storm threshold was met ` +
          `(${compactions} consecutive compaction events with no substantive progress ` +
          `${stormSessionClause(stormSession)}, storm threshold ${threshold}); reclassified from ` +
          `success so the caller can resume from durable state. Preserved final text: ${preserved}`,
        true,
        "failed",
        "",
        deps.usage,
      ),
      timeout: deps.timeoutDetails("storm", stormSession),
      resume: {
        project_path: deps.directory,
        agent_name: deps.agent,
        pending_checkpoint_step: deps.checkpointStep ?? null,
      },
    })
  }
  return deps.withChild(
    failedResult(
      deps.provenance,
      "synthetic_final_text",
      `invoke_agent final text structurally matches a ${structure}, not a real completion; ` +
        `reclassified from success as retryable. Preserved final text: ${preserved}`,
      true,
      "failed",
      "",
      deps.usage,
    ),
  )
}


export interface AbortCauseResultDeps {
  readonly abortCause: "cancelled" | "timeout" | "idle" | "storm" | null
  readonly idleTimeoutMilliseconds: number | undefined
  readonly stormCompactions: number
  readonly stormSessionID: string | null
  /** Raw (un-normalized) storm threshold; normalized inside. */
  readonly stormThreshold: number | undefined
  readonly provenance: InvocationProvenance
  readonly directory: string
  readonly agent: string
  readonly checkpointStep?: string
  readonly timeoutDetails: (kind: TimeoutKind, stormSession?: string | null) => TimeoutDetails
  readonly withChild: (result: InvokeAgentResult) => InvokeAgentResult
  readonly error: unknown
}

/**
 * Map the watchdog's recorded abort cause (or an unexpected error) to the
 * limit-ended result shape shared by both executors. First cause wins;
 * causes are recorded by the watchdog, never overwritten by later ones.
 */
export function shapeAbortCauseResult(deps: AbortCauseResultDeps): InvokeAgentResult {
  if (deps.abortCause === "timeout") {
    return deps.withChild({
      ...failedResult(deps.provenance, "timeout", "invoke_agent run timed out", true),
      timeout: deps.timeoutDetails("wall_clock"),
    })
  }
  if (deps.abortCause === "idle") {
    return deps.withChild({
      ...failedResult(
        deps.provenance,
        "idle_timeout",
        `invoke_agent run made no progress for ${deps.idleTimeoutMilliseconds} ms`,
        true,
      ),
      timeout: deps.timeoutDetails("idle"),
    })
  }
  if (deps.abortCause === "storm") {
    const threshold = normalizeStormThreshold(deps.stormThreshold)
    return deps.withChild({
      ...failedResult(
        deps.provenance,
        "context_thrash",
        `invoke_agent run recorded ${deps.stormCompactions} consecutive compaction events ` +
          `with no substantive progress ${stormSessionClause(deps.stormSessionID)} ` +
          `(storm threshold ${threshold}); aborting so the caller can resume from durable state`,
        true,
      ),
      timeout: deps.timeoutDetails("storm", deps.stormSessionID),
      resume: {
        project_path: deps.directory,
        agent_name: deps.agent,
        pending_checkpoint_step: deps.checkpointStep ?? null,
      },
    })
  }
  if (deps.abortCause === "cancelled") {
    return deps.withChild(failedResult(deps.provenance, "cancelled", "invoke_agent run was cancelled", false, "cancelled"))
  }
  return deps.withChild(failedResult(deps.provenance, "invocation_failed", errorText(deps.error), true))
}
