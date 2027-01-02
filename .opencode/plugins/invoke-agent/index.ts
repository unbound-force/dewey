import { Buffer } from "node:buffer"
import { constants, open, realpath } from "node:fs/promises"
import { resolve, sep } from "node:path"

import { tool, type PluginInput, type PluginModule } from "@opencode-ai/plugin"
import { Plugin as V2Plugin } from "@opencode/plugin"
import { z } from "zod"

import {
  DEFAULT_TIMEOUT_MILLISECONDS,
  MAX_PROMPT_FILE_BYTES,
  PromptSchema,
  PromptFileSchema,
  TimeoutSchema,
  VariantSchema,
  directModelIdentity,
  errorText,
  executeAgentSession,
  failedResult,
  resolveHostModel,
  sanitizeInvocationError,
  validateTimeout,
  type InvocationProvenance,
  type InvokeAgentResult,
  type ModelIdentity,
} from "../../lib/agent-executor.js"
import { executeAgentSessionV2, resolveHostModelV2, type V2SessionDomain } from "../../lib/agent-executor-v2.js"
import {
  createBunYamlParser,
  parseReviewerManifest,
  type YamlParser,
} from "../../lib/reviewer-manifest.js"

// Re-exports for backward compatibility — existing consumers import these from invoke-agent.
export {
  type ModelIdentity,
  type InvocationTokens,
  type InvocationUsage,
  type InvocationError,
  type InvocationProvenance,
  type InvokeAgentResult,
  sanitizeInvocationError,
} from "../../lib/agent-executor.js"

const MANIFEST_PATH = ".uf/reviewer-capabilities.yaml"

/**
 * Read a file confined to the project root. The promptFile argument is
 * caller-controlled: an absolute path or a `../` escape would otherwise
 * let a model or injected parent read any process-readable file into
 * the child-session prompt. Both the v1 and v2 bindings share this.
 *
 * Confinement pipeline: root realpath, lexical target check, target
 * realpath check, then a single fd opened with O_RDONLY | O_NOFOLLOW
 * with isFile/size checks before allocation. Residual (documented, not
 * mitigated — threat model is a local agent session): O_NOFOLLOW covers
 * only the final path component; an intermediate directory swapped for a
 * symlink between the realpath check and open() can still redirect the
 * read. Closing that fully needs openat2(RESOLVE_BENEATH) (Linux-only)
 * or a per-component fd chain; tracked as a limitation.
 */
export async function readProjectFile(root: string, relativePath: string, maxBytes = MAX_PROMPT_FILE_BYTES): Promise<string> {
  const resolvedRoot = await realpath(root)
  const target = resolve(resolvedRoot, relativePath)
  if (target !== resolvedRoot && !target.startsWith(resolvedRoot + sep)) {
    throw new Error("promptFile escapes the project directory")
  }
  const resolvedTarget = await realpath(target)
  if (resolvedTarget !== resolvedRoot && !resolvedTarget.startsWith(resolvedRoot + sep)) {
    throw new Error("promptFile escapes the project directory")
  }
  const handle = await open(resolvedTarget, constants.O_RDONLY | constants.O_NOFOLLOW)
  try {
    const stat = await handle.stat()
    if (!stat.isFile()) {
      throw new Error("promptFile is not a regular file")
    }
    if (stat.size > maxBytes) {
      throw new Error("promptFile content exceeds 4 MiB UTF-8")
    }
    return await handle.readFile("utf8")
  } finally {
    await handle.close()
  }
}

const AgentSchema = z.string().max(128).regex(/^divisor-[a-z0-9-]{1,63}$/)
const ModelSchema = z
  .string()
  .max(256)
  .refine((value) => {
    const separator = value.indexOf("/")
    return separator > 0 && separator < value.length - 1
  }, "model must contain non-empty provider and model-id values separated by the first slash")
/** Field schemas shared by the v1 tool args and the v2 JSON Schema emission. */
const InvokeAgentArgs = {
  agent: AgentSchema.describe("Manifest-declared divisor-* review agent."),
  prompt: PromptSchema.optional().describe("Bounded full prompt for this single planned run."),
  promptFile: PromptFileSchema.optional().describe(
    "Path to a file containing the prompt text, resolved against and confined to the project directory; paths escaping the project root are rejected. Mutually exclusive with prompt. Max 1024 chars.",
  ),
  model: ModelSchema.optional().describe(
    "Optional direct provider/model-id selected by the dispatch plan. Include the full slug with any @suffix (e.g. provider/model-id@default).",
  ),
  variant: VariantSchema.optional().describe("Optional direct-model runtime variant."),
  read_only: z.boolean().optional().describe("Invocation provenance only; does not alter permissions."),
  timeout: TimeoutSchema.optional().describe("Optional run timeout in milliseconds (bounded to 1_800_000)."),
}

const InvokeAgentInputSchema = z
  .object(InvokeAgentArgs)
  .strict()
  .superRefine((input, context) => {
    if (input.model === undefined && input.variant !== undefined) {
      context.addIssue({
        code: "custom",
        path: ["variant"],
        message: "variant requires an explicit model; host runs replay the active parent variant",
      })
    }
    if (input.prompt !== undefined && input.promptFile !== undefined) {
      context.addIssue({
        code: "custom",
        path: ["promptFile"],
        message: "prompt and promptFile are mutually exclusive",
      })
    }
    if (input.prompt === undefined && input.promptFile === undefined) {
      context.addIssue({
        code: "custom",
        path: ["prompt"],
        message: "one of prompt or promptFile is required",
      })
    }
  })

type ValidatedInput = z.output<typeof InvokeAgentInputSchema>

/** Structural calling-session context shared by the v1 and v2 tool boundaries. */
export interface InvokeAgentHostContext {
  readonly sessionID: string
  readonly messageID: string
  readonly directory: string
  readonly abort: AbortSignal
}

/** v2 runtime binding: the session domain plus the directory captured at plugin setup. */
export interface InvokeAgentV2Binding {
  readonly session: V2SessionDomain
  readonly directory: string
  readonly signal: AbortSignal
}

/** Injectable I/O, client, parser, and timeout boundary used by invoke_agent. */
export interface InvokeAgentDependencies {
  readonly client: PluginInput["client"] | undefined
  readonly readText: (relativePath: string) => Promise<string>
  readonly parseYaml: YamlParser
  readonly timeoutMilliseconds: number
  /** When present, the v2 code path executes (invokeAgentV2 tool adapter). */
  readonly v2?: InvokeAgentV2Binding
}

function initialProvenance(input: ValidatedInput): InvocationProvenance {
  return {
    agent: input.agent,
    requested_model: input.model ?? null,
    requested_variant: input.model === undefined ? null : (input.variant ?? null),
    resolved_parent_model: null,
    resolved_parent_variant: null,
    reported_child_model: null,
    model_mismatch: false,
    read_only: input.read_only ?? true,
  }
}

async function validateReviewAgent(input: ValidatedInput, dependencies: InvokeAgentDependencies): Promise<void> {
  const text = await dependencies.readText(MANIFEST_PATH)
  const manifest = parseReviewerManifest(text, dependencies.parseYaml)
  const reviewer = manifest.reviewers.find((candidate) => candidate.agent === input.agent)
  if (reviewer === undefined) {
    throw new Error(`agent ${input.agent} is absent from the reviewer manifest`)
  }
  if (reviewer.capability !== "review") {
    throw new Error(`agent ${input.agent} has content capability and cannot perform a review invocation`)
  }
}

/**
 * Executes exactly one manifested Divisor review-agent run.
 * @param rawInput Untrusted invocation arguments from the OpenCode tool boundary.
 * @param context Calling tool context used for parenting, host resolution, and cancellation.
 * @param dependencies Injected client, manifest reader/parser, and bounded timeout.
 * @returns Child text, nullable reported usage, and separated request/runtime provenance.
 */
export async function invokeAgent(
  rawInput: unknown,
  context: InvokeAgentHostContext,
  dependencies: InvokeAgentDependencies,
): Promise<InvokeAgentResult> {
  const parsed = InvokeAgentInputSchema.safeParse(rawInput)
  if (!parsed.success) {
    const placeholder: InvocationProvenance = {
      agent: "invalid",
      requested_model: null,
      requested_variant: null,
      resolved_parent_model: null,
      resolved_parent_variant: null,
      reported_child_model: null,
      model_mismatch: false,
      read_only: true,
    }
    return failedResult(placeholder, "invalid_input", parsed.error.message, false)
  }

  const input = parsed.data
  const timeoutMilliseconds = input.timeout ?? dependencies.timeoutMilliseconds
  let provenance = initialProvenance(input)

  // Resolve prompt text: inline prompt or file-backed prompt.
  let promptText: string
  if (input.promptFile !== undefined) {
    try {
      const fileContent = await dependencies.readText(input.promptFile)
      if (Buffer.byteLength(fileContent, "utf8") > MAX_PROMPT_FILE_BYTES) {
        return failedResult(provenance, "invalid_input", "promptFile content exceeds 4 MiB UTF-8", false)
      }
      promptText = fileContent
    } catch (error: unknown) {
      return failedResult(provenance, "prompt_file_read_failed", sanitizeInvocationError(errorText(error)), false)
    }
  } else {
    // superRefine guarantees exactly one of prompt/promptFile is present.
    promptText = input.prompt!
  }

  try {
    validateTimeout(timeoutMilliseconds)
    await validateReviewAgent(input, dependencies)
  } catch (error: unknown) {
    return failedResult(provenance, "invalid_invocation", errorText(error), false)
  }

  // The v1 path always carries a client; fail closed before any model
  // resolution work when a caller supplies neither binding.
  if (dependencies.v2 === undefined && dependencies.client === undefined) {
    return failedResult(provenance, "invalid_invocation", "v1 invoke_agent requires a v1 client binding", false)
  }

  // Resolve model: host introspection or direct model identity.
  let selectedModel: ModelIdentity
  let selectedVariant: string | undefined
  if (input.model === undefined) {
    let host
    try {
      if (dependencies.v2 !== undefined) {
        host = await resolveHostModelV2(dependencies.v2.session, context.sessionID, context.messageID, context.abort)
      } else {
        const v1Client = dependencies.client
        if (v1Client === undefined) {
          return failedResult(provenance, "invalid_invocation", "v1 invoke_agent requires a v1 client binding", false)
        }
        host = await resolveHostModel(
          { client: v1Client, sessionID: context.sessionID, messageID: context.messageID, directory: context.directory },
          context.abort,
        )
      }
    } catch (error: unknown) {
      if (context.abort.aborted) {
        return failedResult(provenance, "cancelled", "invoke_agent run was cancelled", false, "cancelled")
      }
      return failedResult(provenance, "host_model_unavailable", errorText(error), true)
    }
    selectedModel = host.identity
    selectedVariant = host.variant
    provenance = {
      ...provenance,
      resolved_parent_model: host.identity.combined,
      resolved_parent_variant: host.variant ?? null,
    }
  } else {
    selectedModel = directModelIdentity(input.model)
    selectedVariant = input.variant
  }

  if (dependencies.v2 !== undefined) {
    return executeAgentSessionV2(
      {
        session: dependencies.v2.session,
        sessionID: context.sessionID,
        directory: context.directory,
        parentAbort: dependencies.v2.signal,
        timeoutMilliseconds,
      },
      input.agent,
      promptText,
      selectedModel,
      selectedVariant,
      input.read_only ?? true,
      provenance,
    )
  }
  return executeAgentSession(
    {
      client: dependencies.client,
      sessionID: context.sessionID,
      directory: context.directory,
      parentAbort: context.abort,
      timeoutMilliseconds,
    },
    input.agent,
    promptText,
    selectedModel,
    selectedVariant,
    input.read_only ?? true,
    provenance,
  )
}

/**
 * Creates the invoke_agent OpenCode tool with isolated runtime dependencies.
 * @param dependencies Client, manifest, parser, and timeout dependencies.
 * @returns The policy-free OpenCode tool definition.
 */
export function createInvokeAgentTool(dependencies: InvokeAgentDependencies): ReturnType<typeof tool> {
  return tool({
    description:
      "Execute one already-planned Divisor review-agent run in a parented child session with explicit model provenance.",
    args: InvokeAgentArgs,
    async execute(args, context): Promise<{ readonly output: string; readonly metadata: Record<string, unknown> }> {
      const result = await invokeAgent(args, context, dependencies)
      return {
        output:
          result.error === null
            ? result.text || "(no text produced)"
            : `invoke_agent error: ${result.error.message}`,
        metadata: { ...result },
      }
    },
  })
}

const INVOKE_AGENT_DESCRIPTION =
  "Execute one already-planned Divisor review-agent run in a parented child session with explicit model provenance."

/** v2 JSON Schema form of the shared input schema (zod 4 `z.toJSONSchema`). */
export const InvokeAgentInputJsonSchema = z.toJSONSchema(InvokeAgentInputSchema)

function resultMetadata(result: InvokeAgentResult): Record<string, unknown> {
  return { ...result }
}

function resultText(result: InvokeAgentResult): string {
  return result.error === null ? result.text || "(no text produced)" : `invoke_agent error: ${result.error.message}`
}

/** Auto-discovered OpenCode plugin exposing the policy-free invoke_agent tool. */
async function setupV2(context: V2Plugin.Context) {
  const directory = context.location.directory
  const registration = await context.tool.transform((editor) => {
    editor.add({
      name: "invoke_agent",
      description: INVOKE_AGENT_DESCRIPTION,
      input: InvokeAgentInputJsonSchema,
      execute: async (rawInput, toolContext) => {
        const signal = toolContext.signal
        const dependencies: InvokeAgentDependencies = {
          client: undefined,
          readText: (relativePath: string): Promise<string> => readProjectFile(directory, relativePath),
          parseYaml: createBunYamlParser(),
          timeoutMilliseconds: DEFAULT_TIMEOUT_MILLISECONDS,
          v2: { session: context.session, directory, signal },
        }
        const result = await invokeAgent(
          rawInput,
          { sessionID: toolContext.sessionID, messageID: toolContext.messageID, directory, abort: signal },
          dependencies,
        )
        return {
          content: resultText(result),
          metadata: resultMetadata(result),
        }
      },
    })
  })
  return async () => {
    await registration.dispose()
  }
}

export const InvokeAgentPlugin = {
  ...V2Plugin.define({ id: "invoke-agent", setup: setupV2 }),
  server: async (input) => {
    const projectRoot = input.worktree || input.directory
    const dependencies: InvokeAgentDependencies = {
      client: input.client,
      readText: async (relativePath: string): Promise<string> => readProjectFile(projectRoot, relativePath),
      parseYaml: createBunYamlParser(),
      timeoutMilliseconds: DEFAULT_TIMEOUT_MILLISECONDS,
    }
    return { tool: { invoke_agent: createInvokeAgentTool(dependencies) } }
  },
} satisfies PluginModule

export default InvokeAgentPlugin
