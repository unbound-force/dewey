# Tasks

## 1. Configuration

- [x] 1.1 `distill.merge` (human/auto) and `distill.audit_sample` (0–1000, default 4) in `ResolveDistillGroupingConfig`; auto without the audit falls back to human.
- [x] 1.2 `dewey doctor` shows both.

## 2. Audit

- [x] 2.1 `tools/distill_audit.go`: new cited units, deterministic sample, judge prompt, verdict parsing, `CitationAudit`.
- [x] 2.2 Run the audit for every written theme; read base learnings from the vault.

## 3. Labels and reporting

- [x] 3.1 Create labels by mode and audit; update labels via `labelChanges` (gate on/off, audit hold and its marker, needs-a-person hold in auto).
- [x] 3.2 PR body: auto preamble, **Citation audit** line, findings, hold marker.
- [x] 3.3 Run artifact schema 3: `merge`, `audits`.
- [x] 3.4 Slash command, tool description, tracked command scaffold.

## 4. Tests

- [x] 4.1 Units: new cited units, sampling, verdict parsing, audit results and failures, prompt bounds, config, label changes, body.
- [x] 4.2 End to end: auto create (pass and hold), human mode audit, human-to-auto update lifting the gate, holding, then lifting the audit's own hold.

## 5. Docs and verify

- [x] 5.1 AGENTS.md Recent Changes.
- [x] 5.2 `go test -race ./...` and the Gaze CRAP gate.
