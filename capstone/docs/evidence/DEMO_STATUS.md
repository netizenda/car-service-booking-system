# Executable demonstration status — 15 December 2026

The `demo/` implementation is a new local prototype, not prior work and linked to CSB-14 and CSB-15; publication and student verification pending. Tests were run with Go 1.23.2 on Linux using `go test -race -v ./...`; all five named tests passed. See `demo-tests.txt` for raw output.

| Test | Actual result | Relevant planned requirements |
|---|---|---|
| TestConcurrentOverlap | PASS: one of two overlapping concurrent reservations succeeds | FR-12 / TC-18 (local only) |
| TestBookingBoundaries | PASS: break overlap and overlapping service rejected; adjacent booking accepted | FR-11/12 |
| TestWorkflowAndOwnership | PASS: ownership, unauthorized transitions, status lifecycle and file reload | FR-03/18/25 |
| TestCancellationReleasesCapacity | PASS: eligible cancellation releases slot | FR-16 |
| TestHTTPAuth | PASS: unauthenticated request and admin booking denied | FR-03 |

The implementation is Go standard library + browser JavaScript + JSON persistence guarded by a process-local mutex. No production authentication, JWT, PostgreSQL transaction, multi-resource concurrency, actual workshop user evaluation, full UI testing or deployment has been verified. The original 47 cases remain a planned verification catalogue; these five tests are not a replacement. Students must run the demo locally, attach real board/PR evidence and complete production MVP later. Fixed policies remain proposed until team review.
