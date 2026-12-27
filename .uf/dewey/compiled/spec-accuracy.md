---
topic: spec-accuracy
tier: draft
compiled_at: 2026-12-27T23:38:20Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - spec-accuracy-20261103T183444-jay-flowers
  - spec-accuracy-20261103T203136-jay-flowers
  - spec-accuracy-20261107T185456-jay-flowers
  - spec-accuracy-20261107T185459-jay-flowers
---

# spec-accuracy

## Verify security guarantees against the exact library predicate

When a spec cites standard-library behavior as a security mitigation, record the function name and its exact conditions so reviewers can check the mitigation against the requirement. [spec-accuracy-20261103T183444-jay-flowers]

In dewey PR #144, `research.md` R8, `contracts/openai-compatible-wire.md`, and `plan.md` D7 all claimed that Go’s `net/http` default redirect policy strips `Authorization` when the destination host differs from the original. [spec-accuracy-20261103T183444-jay-flowers] In fact, `shouldCopyHeaderOnRedirect` uses `isDomainOrSubdomain` to allow forwarding to the same host and to subdomains, without checking the scheme. [spec-accuracy-20261103T183444-jay-flowers] The only redirect test covered an unrelated host, where the default policy does strip the header, so the artifacts, test, and implementation agreed while the spec’s requirement that `Authorization` MUST NOT be forwarded across hosts went unimplemented. [spec-accuracy-20261103T183444-jay-flowers]

## Sweep all feature artifacts when a mechanism changes

When a fix replaces a security mechanism, search the entire feature directory for the old mechanism’s name and the requirement IDs cited alongside it; include `tasks.md` as well as the contract, plan, and research. [spec-accuracy-20261103T203136-jay-flowers] In dewey 017, the wire contract, plan D7, and research R8 were updated to reflect the move from default redirects to an explicit `CheckRedirect`, but T007 still said it relied on `net/http`’s default cross-host redirect behavior. [spec-accuracy-20261103T203136-jay-flowers] T007, T013, and R8 also cited FR-018 for a redirect rule that actually lived in the spec’s edge cases. [spec-accuracy-20261103T203136-jay-flowers]

## State the unit for every length threshold

In Go specs, proposals, and GoDoc, name the unit explicitly: write “at least 2 bytes” for a `len` threshold or “at least 2 runes” for a threshold measured with `utf8.RuneCountInString`. [spec-accuracy-20261107T185456-jay-flowers, spec-accuracy-20261107T185459-jay-flowers] ASCII-only cases hide the difference: a single CJK rune encoded in three bytes or an accented Latin rune encoded in two bytes passes a two-byte minimum but not a two-rune minimum. [spec-accuracy-20261107T185456-jay-flowers, spec-accuracy-20261107T185459-jay-flowers]

In search-compound-terms (dewey PR #157, issue #149), `splitCompound` deliberately reused `tokenize`’s byte-length filter with `len(p) >= 2`, but the delta spec, proposal, design, GoDoc, and `AGENTS.md` entry said “characters”; the mismatch surfaced at review. [spec-accuracy-20261107T185456-jay-flowers, spec-accuracy-20261107T185459-jay-flowers] When a threshold inherits a protected convention, document both the actual unit and the reason for it: “at least 2 bytes, matching `tokenize`’s term-length convention.” [spec-accuracy-20261107T185456-jay-flowers, spec-accuracy-20261107T185459-jay-flowers] Because `tokenize` feeds both the search index and `SortByRelevance`, switching the inherited filter to rune counts would drop single multibyte runes that it currently indexes; that behavior change requires explicit human authorization. [spec-accuracy-20261107T185459-jay-flowers]

By contrast, fix-chunk-overflow (issue #37) corrected logged lengths to use rune counts because the chunking contract was already character-based. [spec-accuracy-20261107T185459-jay-flowers]
