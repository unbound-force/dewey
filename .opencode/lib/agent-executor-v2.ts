/**
 * OpenCode v2 executor for Divisor plugin runs (#714, Workstream 1).
 *
 * The v1 path (agent-executor.ts + delegation-budget.ts against the
 * v1 plugin client) preserves its behavior and its tests, not its
 * bytes: the watchdog extraction (executor-watchdog.ts) and the
 * ProbeClient interface in delegation-budget.ts touch both v1 files
 * without changing what the v1 executor does. This module implements
 * the same contract on the v2 plugin API:
 *
 * - child session create: `ctx.session.create({ parentID, title, agent,
 *   model: { id, providerID, variant }, location })` — agent and model
 *   are session properties in v2, not prompt body fields
 * - blocking prompt: `session.prompt` admits an inbox item and does
 *   not block, so the run waits with `session.wait` and reads the
 *   transcript with `session.context`
 * - usage/cost: read directly from the assistant message
 *   (`cost`, `tokens`) — no step-finish part walk
 * - child errors: the assistant message's `error` carries the v2
 *   `SessionError` shape (`{ type, message, status?, response?,
 *   retryAfterMs? }`); an interrupted child ends with `finish: "error"`
 *   and `error.type: "aborted"` (spike R7) — `name` and
 *   `data.isRetryable` are v1-only fields, never sent by v2
 * - abort: `session.interrupt({ sessionID, resume: false })`
 *   (the v2 API has no `continue` flag; the closed-session form is
 *   `resume: false`)
 * - probes/ancestry: served through a structural adapter mirroring the
 *   v1 `{ data?: … }` envelope, so delegation-budget.ts runs unchanged
 *
 * Everything around the child session's lifetime — the hierarchical
 * budget, wall clock, idle watchdog, compaction-storm detector, and
 * best-effort interrupt — lives in executor-watchdog.ts and is shared
 * with the v1 path. The v2 client methods accept `{ signal }` as the
 * second argument; every call below threads the linked abort so a
 * timeout or parent cancel rejects the in-flight request instead of
 * leaking the child run.
 */

import type { Plugin as V2Plugin } from "@opencode/plugin"

import { probeSubtreeActivity, registerDeadline, type SyntheticTextKind } from "./delegation-budget.js"
import type { ProbeClient } from "./delegation-budget.js"
import { createExecutorWatchdog } from "./executor-watchdog.js"
import {
  budgetExhaustedResult,
  errorText,
  failedResult,
  reportedModel,
  shapeAbortCauseResult,
  shapeSyntheticFinalText,
  StructuralHostModelError,
  type InvocationProvenance,
  type InvocationUsage,
  type InvokeAgentResult,
  type ModelIdentity,
} from "./agent-executor.js"
import { MAX_RECOVERY_MESSAGES, summarizeTranscript, type TranscriptSummary } from "./report-recovery.js"

// ── Types ───────────────────────────────────────────────────

export type V2SessionDomain = V2Plugin.Context["session"]
export type V2SessionMessageInfo = Awaited<ReturnType<V2SessionDomain["context"]>>[number]

export interface V2ExecutorDependencies {
  readonly session: V2SessionDomain
  readonly sessionID: string
  readonly directory: string
  readonly parentAbort: AbortSignal
  readonly timeoutMilliseconds: number
  readonly idleTimeoutMilliseconds?: number
  readonly idlePollMilliseconds?: number
  readonly stormThreshold?: number
  readonly checkpointStep?: string
  readonly deferWallClockWhileActive?: boolean
  readonly now?: () => number
}

// ── v2 → MessageLike mapping (probe compatibility) ─────────

interface MappedPart {
  readonly id?: unknown
  readonly type: string
  readonly text?: string
  readonly tool?: string
  readonly state?: {
    readonly status?: unknown
    readonly output?: unknown
    readonly title?: unknown
    readonly metadata?: unknown
  }
}

interface MappedMessage {
  readonly info?: {
    readonly id?: unknown
    readonly role?: unknown
    readonly mode?: unknown
    readonly agent?: unknown
    readonly time?: { readonly completed?: unknown }
    readonly error?: unknown
  }
  readonly parts?: readonly MappedPart[]
}

function toolOutputText(content: ReadonlyArray<{ readonly type: string; readonly text?: string }> | undefined): string | undefined {
  if (content === undefined) {
    return undefined
  }
  const text = content
    .filter((part) => part.type === "text" && typeof part.text === "string")
    .map((part) => part.text as string)
    .join("\n")
  return text.length > 0 ? text : undefined
}

/** Map one v2 session message into the structural shape the probe machinery reads. */
export function v2MessageToMessageLike(message: V2SessionMessageInfo): MappedMessage {
  const base = { id: message.id, time: { completed: "time" in message ? (message.time as { completed?: number }).completed : undefined } }
  switch (message.type) {
    case "assistant": {
      const parts = message.content.map((part): MappedPart => {
        if (part.type === "text") {
          return { type: "text", text: part.text }
        }
        if (part.type === "reasoning") {
          return { type: "reasoning", text: part.text }
        }
        const state: Record<string, unknown> | null | undefined =
          typeof part === "object" && part !== null && "state" in part
            ? (part as { state?: Record<string, unknown> | null }).state
            : undefined
        const metadata =
          state !== null && typeof state === "object" && "metadata" in state
            ? (state as { metadata?: unknown }).metadata
            : undefined
        const status =
          state !== null && typeof state === "object" && typeof state.status === "string" ? state.status : "running"
        return {
          id: part.id,
          type: "tool",
          tool: part.name,
          state: {
            status,
            output: status === "completed" ? toolOutputText((state as { content?: ReadonlyArray<{ readonly type: string; readonly text?: string }> }).content) : undefined,
            title: undefined,
            metadata,
          },
        }
      })
      return {
        info: {
          ...base,
          role: "assistant",
          agent: message.agent,
          time: { completed: message.time.completed },
          error: message.error,
        },
        parts,
      }
    }
    case "compaction":
      return { info: { ...base, role: "assistant", mode: "compaction" }, parts: [] }
    case "user":
      return { info: { ...base, role: "user" }, parts: [{ type: "text", text: message.text }] }
    case "synthetic":
      return {
        info: { ...base, role: "user", agent: "assistant" },
        parts: [{ type: "text", text: message.text }],
      }
    case "system":
      return { info: { ...base, role: "system" }, parts: [] }
    case "shell":
      return { info: { ...base, role: "user" }, parts: [] }
    default:
      return { info: { ...base, role: "assistant" }, parts: [] }
  }
}

/** Children-page size for the probe walk: one past the probe session cap. */
const CHILDREN_PROBE_LIMIT = 33

/**
 * Structural v1-envelope adapter over the v2 session domain, for the probe
 * machinery. Threads each probe call's AbortSignal through to the v2
 * request (a wall-clock/idle/storm/parent-cancel abort rejects the
 * in-flight read) and honors the window limit by slicing the mapped
 * messages to the requested size. Note: the v2 context endpoint has no
 * server-side window, so every poll still fetches the full transcript —
 * the slice bounds only the mapping work, and each poll is O(transcript).
 */
export function createV2ProbeClient(session: V2SessionDomain): ProbeClient {
  const opts = (signal?: AbortSignal) => (signal === undefined ? undefined : { signal })
  return {
    session: {
      get: async ({ path, signal }) => {
        const info = await session.get({ sessionID: path.id }, opts(signal))
        return { data: { parentID: info.parentID } }
      },
      messages: async ({ path, signal, query }) => {
        const messages = await session.context({ sessionID: path.id }, opts(signal))
        const limit = query?.limit
        const windowed = limit === undefined ? messages : messages.slice(-limit)
        return { data: windowed.map(v2MessageToMessageLike) }
      },
      children: async ({ path, signal }) => {
        // One past MAX_PROBE_SESSIONS (32) so the probe can detect the cap
        // being hit; mirrors the adapter's page contract.
        const response = await session.list({ parentID: path.id, limit: CHILDREN_PROBE_LIMIT }, opts(signal))
        return {
          data: response.data.map((child) => ({ id: child.id, time: { created: child.time.created } })),
        }
      },
    },
  }
}

/**
 * v2 twin of readChildTranscript (report-recovery.ts): reads a child
 * session's persisted transcript through the v2 context endpoint and
 * maps each message through v2MessageToMessageLike so summarizeTranscript
 * runs unchanged. The v2 context endpoint has no server-side window, so
 * the v1 MAX_RECOVERY_MESSAGES cap is applied client-side to the mapped
 * tail. Like the v1 original, everything fails open: an unreadable
 * transcript yields null, never an error.
 *
 * @param session v2 session domain of the parent plugin context.
 * @param childSessionID Child session whose transcript is read.
 * @returns The transcript summary, or null when unavailable.
 */
export async function readChildTranscriptV2(
  session: V2SessionDomain,
  childSessionID: string,
): Promise<TranscriptSummary | null> {
  try {
    const messages = await session.context({ sessionID: childSessionID })
    return summarizeTranscript(messages.slice(-MAX_RECOVERY_MESSAGES).map(v2MessageToMessageLike))
  } catch {
    return null
  }
}

// ── v2 final-assistant extraction ───────────────────────────

export interface V2AssistantOutcome {
  readonly text: string
  readonly usage: InvocationUsage | null
  readonly model: string | null
  readonly variant: string | undefined
  readonly finishReason: string | null
  readonly error: unknown
}

function assistantPartsText(content: V2SessionMessageInfo & { readonly type: "assistant" }): string {
  return content.content
    .filter(
      (part): part is Extract<typeof part, { readonly type: "text" }> =>
        part.type === "text" && (part as { ignored?: boolean }).ignored !== true,
    )
    .map((part) => part.text)
    .join("\n\n")
    .trim()
}

/** Extract the final assistant turn and its usage from a v2 context read. */
export function extractV2Assistant(messages: ReadonlyArray<V2SessionMessageInfo>): V2AssistantOutcome {
  let assistant: (V2SessionMessageInfo & { readonly type: "assistant" }) | undefined
  for (let index = messages.length - 1; index >= 0; index -= 1) {
    const message = messages[index]
    if (message.type === "assistant") {
      assistant = message as V2SessionMessageInfo & { readonly type: "assistant" }
      break
    }
  }
  if (assistant === undefined) {
    return { text: "", usage: null, model: null, variant: undefined, finishReason: null, error: undefined }
  }
  const model = reportedModel(assistant.model.providerID, assistant.model.id)
  const text = assistantPartsText(assistant)
  const usage: InvocationUsage | null =
    assistant.cost === undefined && assistant.tokens === undefined
      ? null
      : {
          cost_usd: assistant.cost ?? null,
          tokens: assistant.tokens === undefined ? null : { input: assistant.tokens.input, output: assistant.tokens.output },
        }
  return {
    text,
    usage,
    model,
    variant: assistant.model.variant,
    finishReason: typeof assistant.finish === "string" && assistant.finish.length > 0 ? assistant.finish : null,
    error: assistant.error,
  }
}

/**
 * Structural read of a v2 child-message error (the `SessionError.Error`
 * shape on an assistant message in the pinned `@opencode/schema`):
 * `type` identifies the failure (`"aborted"` after an interrupt, spike
 * R7), `message` is the human-readable text, and `retryAfterMs` is the
 * provider's retry delay when it asked for one. The v1-shaped `name` /
 * `data.isRetryable` fields the v1 executor reads do not exist on v2,
 * so they are deliberately absent here — reading them would silently
 * classify every v2 abort as `unknown` and retryable.
 */
export interface V2MessageError {
  readonly type?: string
  readonly message?: string
  readonly retryAfterMs?: number
}

/** Narrow an unknown v2 message error onto the structural shape above. */
export function readV2MessageError(error: unknown): V2MessageError {
  if (typeof error !== "object" || error === null) {
    return {}
  }
  const candidate = error as { type?: unknown; message?: unknown; retryAfterMs?: unknown }
  return {
    type: typeof candidate.type === "string" ? candidate.type : undefined,
    message: typeof candidate.message === "string" ? candidate.message : undefined,
    retryAfterMs: typeof candidate.retryAfterMs === "number" ? candidate.retryAfterMs : undefined,
  }
}

/**
 * Introspect the host session's current assistant message to resolve
 * the active host model identity and variant (v2 counterpart of
 * resolveHostModel in agent-executor.ts).
 * @throws {StructuralHostModelError} When the current message is not assistant
 *   or the identity cannot be reported.
 */
export async function resolveHostModelV2(
  session: V2SessionDomain,
  sessionID: string,
  messageID: string,
  signal?: AbortSignal,
): Promise<{ readonly identity: ModelIdentity; readonly variant: string | undefined }> {
  const messages = await session.context({ sessionID }, signal === undefined ? undefined : { signal })
  const message = messages.find((candidate) => candidate.id === messageID)
  if (message === undefined || message.type !== "assistant") {
    throw new StructuralHostModelError(
      "current message is not an assistant message",
      "re-invoke the command so host introspection reads the current assistant turn",
    )
  }
  const assistant = message as V2SessionMessageInfo & { readonly type: "assistant" }
  const combined = reportedModel(assistant.model.providerID, assistant.model.id)
  if (combined === null || combined.length > 256) {
    throw new StructuralHostModelError(
      "current assistant model identity is unavailable",
      "run the command from a provider that reports the active model identity",
    )
  }
  return {
    identity: { providerID: assistant.model.providerID, modelID: assistant.model.id, combined },
    variant: assistant.model.variant,
  }
}

// ── v2 executor ─────────────────────────────────────────────

/**
 * Executes one child agent session against the v2 session domain.
 * Semantics mirror executeAgentSession (agent-executor.ts); see that
 * function's documentation for the budget, idle-watchdog, and
 * compaction-storm contracts.
 */
export async function executeAgentSessionV2(
  deps: V2ExecutorDependencies,
  agent: string,
  promptText: string,
  model: ModelIdentity,
  variant: string | undefined,
  read_only: boolean,
  provenance: InvocationProvenance,
): Promise<InvokeAgentResult> {
  const probeClient = createV2ProbeClient(deps.session)
  const watchdog = await createExecutorWatchdog({
    probeClient,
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
      // v2 has no `continue` flag on interrupt; `resume: false` closes the session.
      await deps.session.interrupt({ sessionID: id, resume: false }, { signal })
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
    const created = await deps.session.create(
      {
        parentID: deps.sessionID,
        title: `${agent} @ ${model.combined}${variant === undefined ? "" : ` (${variant})`}`,
        agent,
        model: { id: model.modelID, providerID: model.providerID, ...(variant === undefined ? {} : { variant }) },
        location: { directory: deps.directory },
      },
      { signal: linkedAbort.signal },
    )
    childID = typeof (created as { id?: unknown } | null) === "object" ? (created as { id?: unknown }).id : undefined
    if (typeof childID !== "string" || childID.length === 0) {
      const detail = (created as { error?: unknown } | null)?.error
      return failedResult(
        provenance,
        "child_create_failed",
        detail === undefined ? "create child session returned no id" : `create child session failed: ${errorText(detail)}`,
        true,
      )
    }
    watchdog.childID = childID
    registerDeadline(childID, watchdog.startedAt + watchdog.effectiveMilliseconds, deps.idleTimeoutMilliseconds)
    if (linkedAbort.signal.aborted) {
      watchdog.abortChild()
      throw linkedAbort.signal.reason
    }

    await deps.session.prompt(
      { sessionID: childID, text: promptText, delivery: "queue" },
      { signal: linkedAbort.signal },
    )
    if (linkedAbort.signal.aborted) {
      throw linkedAbort.signal.reason
    }

    await deps.session.wait({ sessionID: childID }, { signal: linkedAbort.signal })
    // v2 prompt() admits the inbox item and returns immediately; the
    // child is still running. The idle/storm watchdogs gate on
    // `settled`, so only wait() returning means the run finished —
    // disarm after the final context read lands, never before: a
    // settled run whose wait() unblocks on anything but true
    // completion can be mislabeled as idle_timeout by the watchdog if
    // it disarms earlier; keeping the wall clock armed through the
    // read is the documented trade-off.
    const messages = await deps.session.context({ sessionID: childID }, { signal: linkedAbort.signal })
    watchdog.markSettled()
    // Reclassify abort-driven outcomes: when the linked abort fired, the
    // child's own error (an interrupt lands as `error.type: "aborted"` in
    // v2, spike R7) must not mask the watchdog's cause. Mirrors the v1
    // guard after prompt returns.
    if (linkedAbort.signal.aborted) {
      throw linkedAbort.signal.reason
    }

    const assistant = extractV2Assistant(messages)
    const childModel = assistant.model
    const mismatch = childModel !== model.combined
    provenance = { ...provenance, reported_child_model: childModel, model_mismatch: mismatch }
    const text = assistant.text
    const usage = assistant.usage
    const finishReason = assistant.finishReason

    if (assistant.error !== undefined) {
      const structured = readV2MessageError(assistant.error)
      return withChild({
        ...failedResult(
          provenance,
          "child_message_error",
          errorText(structured.message ?? assistant.error),
          structured.type !== "aborted",
          "failed",
          text,
          usage,
        ),
        message_error_name: structured.type ?? "unknown",
      })
    }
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

    const syntheticResult = await shapeSyntheticFinalText({
      probeFinal: () => probeSubtreeActivity(probeClient, childID as string, deps.directory, linkedAbort.signal),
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
