---
topic: path-safety
tier: draft
compiled_at: 2026-12-14T08:28:07Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - path-safety-20261105T141102-jay-flowers
  - path-safety-20261105T161509-jay-flowers
  - path-safety-20261105T180334-jay-flowers
---

# path-safety

## Learning identities are untrusted path components

In dewey, `store_learning` uses `normalizeTag` and `resolveAuthor` to normalize identities to `[a-z0-9-]`, but `reIngestLearnings` builds page names verbatim from YAML frontmatter `identity` values in `.uf/dewey/learnings/`, whose Git-synced files are treated as untrusted artifacts [path-safety-20261105T141102-jay-flowers]. A store lookup therefore does not make a learning page name safe to use as a filesystem path component, and stripping the `learning/` prefix does not validate the remaining identity [path-safety-20261105T141102-jay-flowers, path-safety-20261105T161509-jay-flowers].

## Path joining does not enforce containment

Go's `filepath.Join` cleans `..` components rather than rejecting them, so a joined path can leave the intended directory and, with enough parent components, escape the root entirely [path-safety-20261105T161509-jay-flowers]. Using `filepath.Join` satisfies the path-joining rule (SC-003) but does not by itself satisfy the containment rule (SC-004) [path-safety-20261105T161509-jay-flowers]. Validate learning identities against `^[a-z0-9-]+$` before joining, or explicitly check that the cleaned result remains under the intended directory [path-safety-20261105T161509-jay-flowers]. In dewey PR #156, `markSupersededFile` in `tools/learning_temporal.go` passed an unchecked identity stripped from a store page name into the join [path-safety-20261105T161509-jay-flowers].

## In-place rewrites need separate symlink protection

In `.uf/dewey/learnings/`, `writeLearningFile` creates files with `O_CREATE|O_EXCL`, which fails if the destination is an existing symlink instead of writing through it [path-safety-20261105T180334-jay-flowers]. By contrast, `markSupersededFile` rewrites existing backups in place with `os.ReadFile` and `os.WriteFile`, both of which follow symlinks [path-safety-20261105T180334-jay-flowers]. An in-place rewrite of these untrusted, Git-synced files needs its own symlink protection; it does not inherit the protection of the exclusive creation path [path-safety-20261105T180334-jay-flowers].
