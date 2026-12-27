---
topic: doctor-tests
tier: draft
compiled_at: 2026-12-27T23:29:49Z
compiled_by: dewey-distill-auto
synthesis_model: gpt-6.2-sol
sources:
  - doctor-tests-20261107T161406-jay-flowers
  - doctor-tests-20261107T161409-jay-flowers
  - doctor-tests-20261107T161411-jay-flowers
---

# doctor-tests

## How doctor renders check status

`dewey doctor` renders each check’s status only as an emoji: `doctorCounter.printCheck` maps PASS to ✅, WARN to ⚠️, FAIL to ❌, and INFO to ℹ️ [doctor-tests-20261107T161409-jay-flowers, doctor-tests-20261107T161411-jay-flowers]. The check line contains the emoji, the check name left-aligned in a 20-character field, and the description; it does not print the internal status labels [doctor-tests-20261107T161406-jay-flowers, doctor-tests-20261107T161409-jay-flowers].

## How to test a check’s verdict

Assert the rendered marker together with the check name in the relevant output section—for example, `"✅ config"` for PASS or `"❌ config"` for FAIL [doctor-tests-20261107T161409-jay-flowers, doctor-tests-20261107T161411-jay-flowers]. Acceptance scenarios that say “MUST report PASS/FAIL” call for these emoji assertions, not assertions on the words PASS or FAIL [doctor-tests-20261107T161409-jay-flowers, doctor-tests-20261107T161411-jay-flowers]. Description assertions such as `"project="` or `"incomplete"` can verify message content, but they still pass if the status argument is flipped and the wrong verdict is displayed [doctor-tests-20261107T161411-jay-flowers].

Follow the marker assertions already in `cli_test.go`: `"✅ vault"` and `"❌ graph.db"` at lines 2986 and 2992, `"✅ .uf/dewey/"` and `"❌ .uf/dewey/"` at lines 3149 and 3370, and `"✅ dcp.jsonc"` at line 3445 [doctor-tests-20261107T161409-jay-flowers].

## Existing assertion gaps

The Synthesis Layer Vertex tests (`TestDoctorCmd_SynthesisVertexConfigured/Misconfigured`) lack marker assertions; treat this as a coverage gap, not a different convention [doctor-tests-20261107T161406-jay-flowers]. The provider-layer gateway tests (`TestDoctorCmd_EmbeddingGateway*`) assert only message content and should not be used as the pattern for new doctor tests [doctor-tests-20261107T161409-jay-flowers].
