---
topic: path-safety
tier: draft
compiled_at: 2026-12-27T23:35:35Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - path-safety-20261105T141102-jay-flowers
  - path-safety-20261105T161509-jay-flowers
  - path-safety-20261105T180334-jay-flowers
  - path-safety-20261107T162509-jay-flowers
  - path-safety-20261107T170005-jay-flowers
  - path-safety-20261107T170011-jay-flowers
  - path-safety-20261107T170926-jay-flowers
---

# path-safety

## Learning identities are untrusted path components

In dewey, `store_learning` uses `normalizeTag` and `resolveAuthor` to normalize identities to `[a-z0-9-]`, but `reIngestLearnings` builds page names verbatim from YAML frontmatter `identity` values in `.uf/dewey/learnings/`, whose Git-synced files are treated as untrusted artifacts [path-safety-20261105T141102-jay-flowers]. A store lookup therefore does not make a learning page name safe to use as a filesystem path component, and stripping the `learning/` prefix does not validate the remaining identity [path-safety-20261105T141102-jay-flowers, path-safety-20261105T161509-jay-flowers].

## Path joining does not enforce containment

Go's `filepath.Join` cleans `..` components rather than rejecting them, so a joined path can leave the intended directory and, with enough parent components, escape the root entirely [path-safety-20261105T161509-jay-flowers]. Using `filepath.Join` satisfies the path-joining rule (SC-003) but does not by itself satisfy the containment rule (SC-004) [path-safety-20261105T161509-jay-flowers]. Validate learning identities against `^[a-z0-9-]+$` before joining, or explicitly check that the cleaned result remains under the intended directory [path-safety-20261105T161509-jay-flowers]. In dewey PR #156, `markSupersededFile` in `tools/learning_temporal.go` passed an unchecked identity stripped from a store page name into the join [path-safety-20261105T161509-jay-flowers].

A later version of `markSupersededFile` rejected separators, a leading dot, and `..` in the identity before calling `filepath.Join`, but that validation did not protect against a symlink at the destination [path-safety-20261107T162509-jay-flowers].

## In-place rewrites need separate symlink protection

In `.uf/dewey/learnings/`, `writeLearningFile` creates files with `O_CREATE|O_EXCL`, which fails if the destination is an existing symlink instead of writing through it [path-safety-20261105T180334-jay-flowers]. By contrast, `markSupersededFile` rewrites existing backups in place with `os.ReadFile` and `os.WriteFile`, both of which follow symlinks [path-safety-20261105T180334-jay-flowers]. An in-place rewrite of these untrusted, Git-synced files needs its own symlink protection; it does not inherit the protection of the exclusive creation path [path-safety-20261105T180334-jay-flowers].

Even with a valid identity, a symlink at the artifact path can redirect the read-modify-write to its target [path-safety-20261107T162509-jay-flowers]. Separately, `os.WriteFile` truncates the file before writing, so a crash or `ENOSPC` can corrupt the very copy meant to survive loss of `graph.db` [path-safety-20261107T170005-jay-flowers].

For durability-critical rewrites of learnings, `compiled/`, and `knowledge/` artifacts, check the existing file with `os.Lstat` and refuse it unless `Mode().IsRegular()` passes, then write the replacement to a temp file in the same directory and install it with `os.Rename` [path-safety-20261107T170005-jay-flowers]. A no-follow open using `O_NOFOLLOW` is another option for guarding access to the existing file [path-safety-20261107T170011-jay-flowers]. `os.Rename` replaces a final-path symlink rather than following it, and `CreateTemp` creates the temporary file with mode `0600` [path-safety-20261107T170005-jay-flowers]. Use a dot-prefixed temp name without a `.md` suffix so a crash leftover is ignored during re-ingestion [path-safety-20261107T170005-jay-flowers, path-safety-20261107T170011-jay-flowers].

The package already has atomic-write precedents: `writeArticle` in `tools/compile.go` writes a dot-prefixed temp file, removes it on error, and renames it into place, and `vault.go` has an `atomicWrite` helper that follows the same pattern [path-safety-20261107T170011-jay-flowers]. When reviewing a new rewrite path for an artifact with hardened creation, check both that the rewrite has its own file-type guard and that it follows the package's atomic-write pattern [path-safety-20261107T170011-jay-flowers].

## Share directory construction across writers

In dewey PR #156, `markSupersededFile` and `writeLearningFile` each constructed the learnings directory inline [path-safety-20261107T170926-jay-flowers]. When adding a second writer, extract directory construction into a shared helper such as `learningsDir()`, so later containment, symlink, or permission hardening has one place to be applied within the package [path-safety-20261107T170926-jay-flowers]. This matters especially for secondary writers such as supersession back-links and backup-file updaters: they may report failures only through a warning such as `supersedes_warning`, making it easy to miss that they bypass safeguards added to the primary writer [path-safety-20261107T170926-jay-flowers].

Keep the per-component `ValidLearningIdentity` check at the call site; sharing directory construction does not validate the identity [path-safety-20261107T170926-jay-flowers]. A struct-method helper only deduplicates within its package: `reIngestLearnings` in `main.go` constructs the directory independently and needs to use a helper shared across that package boundary to be covered [path-safety-20261107T170926-jay-flowers].
