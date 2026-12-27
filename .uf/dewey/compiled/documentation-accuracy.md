---
topic: documentation-accuracy
tier: draft
compiled_at: 2026-12-27T23:30:46Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - documentation-accuracy-20261103T183440-jay-flowers
  - documentation-accuracy-20261111T000521-jay-flowers
  - documentation-accuracy-20261111T202617-jay-flowers
  - documentation-accuracy-20261111T224154-jay-flowers
---

# documentation-accuracy

## Verify security guarantees against actual defaults

When a security mitigation relies on a standard library default, document the exact conditions under which the default provides the guarantee and test the boundary cases before making a categorical claim in a contract [documentation-accuracy-20261103T183440-jay-flowers].

In dewey PR #144, research.md R8 assumed that `net/http` strips the `Authorization` header on every cross-host redirect and rejected an explicit `CheckRedirect` as “risk without benefit” [documentation-accuracy-20261103T183440-jay-flowers]. The assumption carried into plan.md D7 and the wire contract’s Redirects section, while the only redirect test covered unrelated hosts—the case where the default actually strips the header [documentation-accuracy-20261103T183440-jay-flowers]. Correct the code, tests, and all artifacts that repeat the guarantee in the same change; otherwise, readers are left with either a false guarantee or an undocumented policy [documentation-accuracy-20261103T183440-jay-flowers].

## Verify documentation targets in the file being changed

Check the target file’s heading tree and existing cross-links before naming a section or anchor in an OpenSpec artifact [documentation-accuracy-20261111T000521-jay-flowers]. In the serialize-supersession-writes design, D5 placed README.md’s “Temporal Validity” under “File-Backed Learnings,” but “File-Backed Learnings” is an AGENTS.md heading; in README.md, “Temporal Validity” is under “Knowledge Stores,” which is under “Knowledge Compilation” [documentation-accuracy-20261111T000521-jay-flowers]. README.md’s “Learning” tool table already has a `store_learning` row linking to `#temporal-validity`, making that row the natural place for a cross-link [documentation-accuracy-20261111T000521-jay-flowers].

## Scope compatibility claims to the outputs they cover

Before promising byte-identical output in a configuration, audit every reachable output, including resolution-failure refusals and messages that share a template with intentionally revised text [documentation-accuracy-20261111T202617-jay-flowers]. In dewey’s gate-config-path-parity review, revising the config-directory resolution Fix string invalidated the claim in AGENTS.md, README.md, and design.md that single-path output stayed byte-identical when `XDG_CONFIG_HOME` was unset [documentation-accuracy-20261111T202617-jay-flowers]. The binding spec delta remained accurate because it promised only “the same verdict and output shape” [documentation-accuracy-20261111T202617-jay-flowers].

## Match documented counts to what is being counted

Verify a tool inventory across configurations against the `AddTool` call sites in server.go, not against the per-configuration bounds in server_test.go’s `TestNewServer_ToolCount` [documentation-accuracy-20261111T224154-jay-flowers]. Dewey’s documented total of 51 MCP tools counts 50 registrations on main plus `verify_candidates` in PR #197 [documentation-accuracy-20261111T224154-jay-flowers]. That total legitimately exceeds `wantMax` by one because the vault-only `reload` tool and the seven Logseq-only DataScript tools never coexist in a single backend [documentation-accuracy-20261111T224154-jay-flowers].
