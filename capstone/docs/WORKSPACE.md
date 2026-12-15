# Repository and task board governance

Existing repository and YouTrack project are retained. Original `main` is preserved; the isolated assignment integration branch is `capstone/assignment-2026-12-15`. Proposed delivery branch `capstone/csb-11-16-delivery` targets that integration branch by PR, not `main`. No historical files are overwritten. Future diploma development can continue independently. The six new cards were confirmed by supplied screenshots on 15 December 2026, all in Queue with acceptance criteria, Serious priority and named assignees. Due date fields and branch protection are not verified.

Board: Queue → Development → Review → Test → On test environment → Done. Proposed WIP limit: one active task per person; configured enforcement not yet verified. Use issue IDs in commits and PR title, link PR back into YouTrack, review before merging, record actual tests and move to Done only when acceptance criteria are verified. For the isolated iteration require one genuine teammate review; repository owner must configure branch protection if supported. The original ten PRs have no formal review recorded.

| Issue | Task | Accountable owner | CLO | Artifact |
|---|---|---|---|---|
| [CSB-11](https://netizenda.youtrack.cloud/issue/CSB-11) | Charter, MVP and Prior Work | Madi | CLO1/CLO3 | CHARTER.md, MVP.md, PRIOR_WORK.md |
| [CSB-12](https://netizenda.youtrack.cloud/issue/CSB-12) | Repository Governance | Danial | CLO3 | WORKSPACE.md, evidence/PR_TEMPLATE.md |
| [CSB-13](https://netizenda.youtrack.cloud/issue/CSB-13) | Booking Logic and Data Model | Danial | CLO1/CLO3 | BOOKING_DESIGN.md, SUPERVISOR_FEEDBACK.md |
| [CSB-14](https://netizenda.youtrack.cloud/issue/CSB-14) | Executable Booking Prototype | Madi | CLO1/CLO3 | capstone/demo/ |
| [CSB-15](https://netizenda.youtrack.cloud/issue/CSB-15) | MVP Testing and Verification | Danial | CLO3 | evidence/demo-tests.txt, evidence/DEMO_STATUS.md |
| [CSB-16](https://netizenda.youtrack.cloud/issue/CSB-16) | Final Submission and Defense | Madi | CLO1/CLO3 | capstone/DEFENSE.md |

## Ownership
Each named assignee is accountable for accepting and validating their task, with the other student consulted and responsible for peer review. AI-assisted drafts and prototype code require student verification; Git account attribution does not establish independent authorship. Both students share final acceptance and defense. If blocked, record the blocker, reassign explicitly and use the linked artifacts to hand off.

## Checkpoint
Verify linked commits, actual PR review, board transitions, WIP settings and browser demo. Do not claim a passed review, configured protection, or completed implementation without evidence. Assignment deadline: 15 December 2026; individual issue due dates still need confirmation.
