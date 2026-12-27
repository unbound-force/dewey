---
topic: frontmatter-parsing
tier: draft
compiled_at: 2026-12-27T23:32:08Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - frontmatter-parsing-20261111T000523-jay-flowers
  - frontmatter-parsing-20261111T021214-jay-flowers
  - frontmatter-parsing-20261111T034050-jay-flowers
---

# frontmatter-parsing

## How guarded rewrites corrupt frontmatter

A line-based frontmatter reader cannot tell from `key:` alone whether the value is empty or whether an indented block follows, possibly after one or more blank lines. [frontmatter-parsing-20261111T000523-jay-flowers, frontmatter-parsing-20261111T034050-jay-flowers]

In dewey’s guarded supersession backup write, misclassifying a block value as unclaimed lets `setFrontmatterKeys` and `replaceOrAppendKey` replace only the key line, leaving the indented children beneath a scalar and making the YAML invalid. [frontmatter-parsing-20261111T000523-jay-flowers]

A line-based guard and writer can also both miss YAML-valid spellings such as `key : value` or a root key with leading indentation, causing the guard to report the key as unclaimed and the writer to append a duplicate that yaml.v3 rejects. [frontmatter-parsing-20261111T021214-jay-flowers]

When `parseLearningFrontmatter` cannot decode the resulting file, `reIngestLearnings` skips it, so the learning silently disappears after `graph.db` loss—the durability failure the guard was meant to prevent. [frontmatter-parsing-20261111T000523-jay-flowers]

## Fail closed before rewriting

Treat any form the guard cannot positively parse as claimed-and-differing rather than unclaimed, and recognize optional whitespace before the colon. [frontmatter-parsing-20261111T021214-jay-flowers]

For a key line with nothing after the colon, skip blank lines and inspect the next non-blank line: indented content means a block value and must trigger refusal, while a non-indented sibling means the value is empty. [frontmatter-parsing-20261111T034050-jay-flowers]

Alternatively, delegate value detection to a real YAML decoder. [frontmatter-parsing-20261111T000523-jay-flowers]

## Test against the re-ingestion parser

Table-test the line-based reader against `yaml.Unmarshal` on the same documents, including valid forms the writer does not emit. [frontmatter-parsing-20261111T034050-jay-flowers]

Run crafted files through the actual guarded writer, then pass the resulting file—including the untouched file on refusal—to `parseLearningFrontmatter` to verify that it remains re-ingestible. [frontmatter-parsing-20261111T000523-jay-flowers, frontmatter-parsing-20261111T021214-jay-flowers]
