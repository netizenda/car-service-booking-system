# Defense preparation — CLO1/CLO3

1. **Scope and MVP:** We used the interview findings and the core booking-to-history workflow. Optional payments, reminders and multimedia add complexity without enabling the core workflow. The initial demo slice is smaller than the full diploma MVP.
2. **Success criteria:** Verify actual reviewed PRs, task ownership, successful critical tests, authorization rejection and one successful reservation under simultaneous conflicting requests. These are acceptance targets, not completed evidence.
3. **Baseline:** Preserve the October report, task screenshot and main snapshot SHA b91e35a0d82f4082351493a12e77b9da2776291c (archive dated 23 October 2026) before new work. A reviewer can check out that SHA and compare later changes.
4. **Governance:** Each real YouTrack issue links to a feature branch, commit and PR; the other student reviews before merge. Main protection and board status must be demonstrated, not merely described.
5. **Handoff:** Danial owns backend and requirements, Madi owns frontend and workspace/test coordination; the other reviews and can take over using documented acceptance criteria and linked changes. Reassign blocked tasks on the board.
6. **Track B:** We prioritize traceability and correctness over feature volume. We defer optional features and test booking integrity and authorization first. Actual outcomes will be reported only once verified.

Local prototype evidence: five tests passed under Go 1.23.2 on Linux. The single-process demo is not the final PostgreSQL-based MVP. The new files are not claimed to be merged or accepted until actual review.
