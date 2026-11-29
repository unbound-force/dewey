---
tag: regression-coverage
author: jay-flowers
category: gotcha
created_at: 2026-11-29T21:14:14Z
identity: regression-coverage-20261129T211414-jay-flowers
tier: draft
as_of: "dewey@552b1a3ac74d2c217de7fbae616a483f6661aa74"
---

A fix for an environment-specific failure can ship with tests that only exercise the degenerate case. Dewey #295's --head owner:branch fix (gh pr create cannot infer the head on fork checkouts when the branch was pushed by explicit refspec) is integration-tested solely against local-path remotes, where remoteOwner resolves to "" — so the pure URL parser (ownerFromRemoteURL) is table-tested but the owner-bearing wiring is never observed returning a non-empty owner. Deleting the composition passes the entire suite. When a fix's triggering scenario needs an environment the fixtures cannot produce, add a direct unit test of the wiring (e.g. remoteOwner over a scratch git repo whose origin URL is git@github.com:owner/repo.git) rather than relying on the degenerate integration arm.
