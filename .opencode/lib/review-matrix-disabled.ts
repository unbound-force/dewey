/**
 * Normalized suppression state for the review matrix `disabled` key.
 *
 * This module is the TypeScript twin of the Go disabled helper
 * `internal/scaffold/review_matrix_disabled.go` (specs/038 T005): it
 * normalizes the two `disabledSpec` shapes the review-matrix v3
 * schema permits — a flat agent list applying to all four dispatch
 * modes, or a per-mode map of mode name to agent list (FR-001) —
 * into (agent, mode) suppression pairs, and answers membership
 * queries for the dispatch planner in
 * `.opencode/plugins/review-dispatch/` (FR-003, FR-004).
 *
 * The helper consumes an already-validated value and never
 * re-validates: rejecting malformed shapes is the schema's and the
 * validator's job (FR-002). Values that reach the helper despite
 * that are skipped, never suppressive — unrecognized shapes,
 * per-mode values that are not lists, non-string list entries, and
 * per-mode keys outside the four dispatch modes contribute no
 * pairs, so garbage input and unknown modes are never suppressed.
 * The helper performs no I/O, keeps no global state, and never
 * throws: normalization has no failure mode to report.
 */

/**
 * The four review dispatch modes the review matrix addresses, in
 * schema order (specs/038 data-model: the four keys of the v3
 * schema's advisorModes and disabledSpec per-mode form). The
 * dispatch planner and every other matrix consumer iterate exactly
 * this set, so the mode list is single-sourced here rather than
 * copied per consumer; the Go twin (ReviewModes) single-sources the
 * same list for the Go consumers. The array is frozen: consumers
 * retain it without affecting later reads (AP-004, no shared
 * mutable state).
 */
export const REVIEW_MODES = Object.freeze(["code", "spec", "triage", "feedback"] as const)

/** One of the four review dispatch modes named in REVIEW_MODES. */
export type ReviewMode = (typeof REVIEW_MODES)[number]

/**
 * Reports whether mode is one of the four dispatch modes. It is the
 * single gate that keeps unknown modes out of the normalized pair
 * set: pairs are stored only for these modes, so a lookup with any
 * other mode misses and the caller observes the documented
 * assumption that unknown modes are never suppressed.
 */
function isReviewMode(mode: string): boolean {
  return REVIEW_MODES.some((candidate) => candidate === mode)
}

/**
 * The normalized set of (agent, mode) suppression pairs derived from
 * the review matrix `disabled` key (specs/038 FR-001, data-model
 * "Disabled Entry"). A flat disabled list suppresses each listed
 * agent in all four dispatch modes; a per-mode map suppresses each
 * listed agent only in the modes that list it.
 *
 * The empty set — absent key, empty list, or empty per-mode map —
 * suppresses nothing. The set is immutable after
 * normalizeDisabledSpec returns, so every query observes a stable
 * answer.
 */
export interface DisabledSet {
  /**
   * Reports whether agent is suppressed from dispatch in mode.
   *
   * Matching is exact and case-sensitive on both arguments: the
   * schema and validator own name, pattern, and case enforcement
   * (FR-002), so the query compares strings without normalization.
   * mode matches only stored canonical dispatch modes — unknown,
   * empty, or wrongly cased modes are never suppressed and return
   * false.
   *
   * @param agent Reviewer agent name.
   * @param mode Dispatch mode name.
   * @returns true when a normalized pair suppresses the agent for the mode.
   */
  readonly isDisabledForMode: (agent: string, mode: string) => boolean
}

/**
 * Records one (agent, mode) pair, dropping modes outside the four
 * dispatch modes. Storing only canonical pairs is what makes
 * isDisabledForMode report unknown modes as never suppressed.
 */
function recordPair(modesByAgent: Map<string, Set<string>>, agent: string, mode: string): void {
  if (!isReviewMode(mode)) {
    return
  }
  let modes = modesByAgent.get(agent)
  if (modes === undefined) {
    modes = new Set<string>()
    modesByAgent.set(agent, modes)
  }
  modes.add(mode)
}

/**
 * Normalizes the schema-validated value of the review matrix
 * `disabled` key into a DisabledSet. It accepts the two shapes the
 * v3 schema's disabledSpec oneOf permits (specs/038 FR-001), in the
 * forms a YAML or JSON parser produces for them:
 *
 * - Flat form: an array of agent names, suppressing each listed
 *   agent in all four dispatch modes.
 * - Per-mode form: a map of mode name to agent array, suppressing
 *   each listed agent only in the modes that list it.
 *
 * An absent key (undefined), null, an empty list, or an empty
 * per-mode map yields an empty set: empty forms suppress nothing
 * (data-model "Disabled Entry").
 *
 * normalizeDisabledSpec does not re-validate its input. The v3
 * schema and the validator reject malformed values — unknown
 * agents, non-list types, mixed shapes, duplicate entries, empty or
 * null entries, wrong-case names — before this helper runs
 * (FR-002), and callers must route validation first. Values that
 * reach the helper despite that are skipped, never suppressive.
 * The helper performs no I/O, keeps no global state, and never
 * throws; normalization has no failure mode to report.
 *
 * @param spec The parsed `disabled` value; any shape is tolerated.
 * @returns The normalized suppression set.
 */
export function normalizeDisabledSpec(spec: unknown): DisabledSet {
  const modesByAgent = new Map<string, Set<string>>()
  if (Array.isArray(spec)) {
    // Flat form: every listed agent is suppressed in each dispatch
    // mode (data-model "Disabled Entry").
    for (const entry of spec) {
      if (typeof entry === "string") {
        for (const mode of REVIEW_MODES) {
          recordPair(modesByAgent, entry, mode)
        }
      }
    }
  } else if (typeof spec === "object" && spec !== null) {
    // Per-mode form: each mode key carries its own agent list.
    // Object.entries sees only own enumerable string keys, so any
    // non-plain object degrades to no pairs — garbage never
    // suppresses.
    for (const [mode, agents] of Object.entries(spec) as [string, unknown][]) {
      if (!Array.isArray(agents)) {
        // Per-mode values that are not lists contribute no pairs.
        continue
      }
      for (const entry of agents) {
        if (typeof entry === "string") {
          recordPair(modesByAgent, entry, mode)
        }
      }
    }
  }
  return {
    isDisabledForMode: (agent: string, mode: string): boolean =>
      modesByAgent.get(agent)?.has(mode) ?? false,
  }
}
