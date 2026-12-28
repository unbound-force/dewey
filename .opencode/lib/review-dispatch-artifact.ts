/**
 * Shared review-dispatch artifact contract.
 *
 * Extracts the on-disk artifact knowledge previously duplicated between
 * the review-dispatch plugin (producer: store directory, envelope
 * discriminator) and the uf-workflow plugin (consumer: envelope parsing
 * for resume detection) — council finding MEDIUM, architect run 76c2845a.
 * The duplication's failure mode is silent fail-open: when the consumer's
 * envelope knowledge drifts from the producer's, resume detection reads
 * no valid artifacts and re-runs full review councils.
 *
 * This module is deliberately free of filesystem access: parsing is a
 * pure string function, testable in isolation (constitution
 * Principle IV).
 */

/** Dispatch artifact store relative to the repo root (flat, repo-global). */
export const DISPATCH_ARTIFACT_DIRECTORY = ".uf/artifacts/dispatch"

/** Envelope discriminator for review-dispatch artifacts. */
export const REVIEW_DISPATCH_ARTIFACT_TYPE = "review-dispatch"

/** Decision fields consumed from one dispatch artifact envelope. */
export interface ReviewDispatchArtifactSummary {
  /** Artifact file name in the flat store (recency tie-break). */
  readonly source: string
  /** Review mode: "specs" (spec review) or "code" (code review). */
  readonly mode: string
  /** Branch the dispatch ran against (envelope context.branch). */
  readonly branch: string
  /** Head SHA the dispatch reviewed (payload.input_context.head_sha). */
  readonly headSha: string
  /** Recorded council verdict (payload.verdict). */
  readonly verdict: string
  /** Envelope write time in epoch ms (a missing timestamp sorts oldest). */
  readonly writtenAt: number
}

/** Type guard for non-null plain objects (untyped JSON payload access). */
function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value)
}

/**
 * Shared envelope validation for both public parsers: proves the parsed
 * value is a review-dispatch envelope and extracts the decision fields.
 * Returns null for anything that does not match the envelope shape so
 * callers skip it (fail-open to "not done").
 */
function envelopeDecisionFields(
  parsed: unknown,
  source: string,
): ReviewDispatchArtifactSummary | null {
  if (!isRecord(parsed)) return null
  if (parsed.artifact_type !== REVIEW_DISPATCH_ARTIFACT_TYPE) return null
  const context = parsed.context
  const payload = parsed.payload
  if (!isRecord(context) || !isRecord(payload)) return null
  const inputContext = payload.input_context
  if (!isRecord(inputContext)) return null
  const mode = payload.mode
  const verdict = payload.verdict
  const branch = context.branch
  const headSha = inputContext.head_sha
  if (
    typeof mode !== "string" ||
    typeof verdict !== "string" ||
    typeof branch !== "string" ||
    typeof headSha !== "string"
  ) {
    return null
  }
  const writtenAt =
    typeof parsed.timestamp === "string" ? Date.parse(parsed.timestamp) : Number.NaN
  return {
    source,
    mode,
    branch,
    headSha,
    verdict,
    // A missing or unparseable timestamp sorts the artifact oldest rather
    // than skipping it: the decision fields above are what make an
    // artifact valid.
    writtenAt: Number.isNaN(writtenAt) ? 0 : writtenAt,
  }
}

/**
 * Parse one dispatch artifact envelope into the decision fields resume
 * detection consumes (payload mode/verdict, context branch, input_context
 * head SHA, envelope write timestamp). Returns null for anything that does
 * not match the review-dispatch envelope shape — malformed JSON, a foreign
 * artifact type, or missing decision fields — so callers skip it
 * (fail-open to "not done").
 */
export function parseReviewDispatchArtifact(
  raw: string,
  source: string,
): ReviewDispatchArtifactSummary | null {
  let parsed: unknown
  try {
    parsed = JSON.parse(raw)
  } catch {
    return null
  }
  return envelopeDecisionFields(parsed, source)
}

/** Lenient per-finding projection for gate rendering (harden-spec-review-gate). */
export interface ReviewDispatchFindingSummary {
  readonly severity: string
  readonly category: string
  readonly description: string
  readonly file: string | null
  readonly line: number | null
}

/**
 * Artifact decision fields plus the finding detail the spec-review gate
 * consumes (HARDEN-001/004, harden-spec-review-gate): the correlation ID
 * identifying the artifact store entry, the raw findings count that
 * anchors per-finding identity, and a lenient per-finding projection whose
 * index `i` is finding identity `String(i + 1)` — the same identity the
 * gate record's finding_ids carry, stable because a finalized artifact
 * never changes.
 */
export interface ReviewDispatchArtifactDetail extends ReviewDispatchArtifactSummary {
  /** Dispatch correlation ID (payload value; source stem as fallback). */
  readonly correlationId: string
  /** Raw length of payload.findings — the identity basis for finding_ids. */
  readonly findingCount: number
  /** Lenient per-finding projection; index i+1 is finding identity "i+1". */
  readonly findings: readonly ReviewDispatchFindingSummary[]
}

/**
 * Parse one dispatch artifact envelope into the detail the spec-review
 * gate consumes: the summary decision fields plus correlation ID and the
 * findings projection. Envelope validation is shared with
 * parseReviewDispatchArtifact so the two parsers cannot drift. Finding
 * entries are projected leniently (missing fields become empty strings or
 * null) because they feed rendering and counting, not gate decisions —
 * the verdict and counts that drive decisions come from the validated
 * envelope fields.
 */
export function parseReviewDispatchArtifactDetail(
  raw: string,
  source: string,
): ReviewDispatchArtifactDetail | null {
  let parsed: unknown
  try {
    parsed = JSON.parse(raw)
  } catch {
    return null
  }
  const summary = envelopeDecisionFields(parsed, source)
  if (summary === null) return null
  const payload = (parsed as Record<string, unknown>).payload as Record<string, unknown>
  const correlationId =
    typeof payload.correlation_id === "string" && payload.correlation_id !== ""
      ? payload.correlation_id
      : source.replace(/\.json$/, "")
  const rawFindings = Array.isArray(payload.findings) ? payload.findings : []
  const findings = rawFindings.map((entry): ReviewDispatchFindingSummary => {
    const record = isRecord(entry) ? entry : {}
    return {
      severity: typeof record.severity === "string" ? record.severity : "",
      category: typeof record.category === "string" ? record.category : "",
      description: typeof record.description === "string" ? record.description : "",
      file: typeof record.file === "string" ? record.file : null,
      line:
        typeof record.line === "number" && Number.isInteger(record.line)
          ? record.line
          : null,
    }
  })
  return { ...summary, correlationId, findingCount: rawFindings.length, findings }
}

/** UUID shape the review-dispatch schema's `$defs.uuid` accepts. */
export const DISPATCH_CORRELATION_ID_PATTERN =
  /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/

/** The identity of one review-council PR dispatch (triage-dispatch-link). */
export interface CouncilPrDispatchSummary {
  /** Artifact file name in the flat store (recency tie-break). */
  readonly source: string
  /** Dispatch correlation ID (payload.correlation_id, a uuid). */
  readonly correlationId: string
  /** Pull request the dispatch reviewed (payload.input_context.pr_number). */
  readonly prNumber: number
  /** Head SHA the dispatch reviewed (payload.input_context.head_sha). */
  readonly headSha: string
  /** Envelope write time in epoch ms (a missing timestamp sorts oldest). */
  readonly writtenAt: number
}

/**
 * Parse one dispatch artifact envelope into the identity of a
 * review-council PR dispatch: correlation ID, PR number, reviewed head
 * and write time. Returns null for anything else — malformed JSON, a
 * foreign artifact type, another command (address-feedback's own Tier 2
 * dispatches, triage-issue), a non-PR input context, or a correlation ID
 * that is not a uuid — so a feedback-triage artifact never names a
 * dispatch the schema would reject (triage-dispatch-link design D2).
 */
export function parseCouncilPrDispatch(raw: string, source: string): CouncilPrDispatchSummary | null {
  let parsed: unknown
  try {
    parsed = JSON.parse(raw)
  } catch {
    return null
  }
  if (!isRecord(parsed) || parsed.artifact_type !== REVIEW_DISPATCH_ARTIFACT_TYPE) return null
  const payload = parsed.payload
  if (!isRecord(payload) || payload.command !== "review-council") return null
  const inputContext = payload.input_context
  if (!isRecord(inputContext) || inputContext.kind !== "pr") return null
  const { correlation_id: correlationId } = payload
  const { pr_number: prNumber, head_sha: headSha } = inputContext
  if (
    typeof correlationId !== "string" ||
    !DISPATCH_CORRELATION_ID_PATTERN.test(correlationId) ||
    typeof prNumber !== "number" ||
    !Number.isInteger(prNumber) ||
    typeof headSha !== "string"
  ) {
    return null
  }
  const writtenAt = typeof parsed.timestamp === "string" ? Date.parse(parsed.timestamp) : Number.NaN
  return {
    source,
    correlationId,
    prNumber,
    headSha,
    writtenAt: Number.isNaN(writtenAt) ? 0 : writtenAt,
  }
}
