# GitHub baseline audit — 15 December 2026

Repository: https://github.com/netizenda/car-service-booking-system
Baseline: [`b91e35a0d82f4082351493a12e77b9da2776291c`](https://github.com/netizenda/car-service-booking-system/commit/b91e35a0d82f4082351493a12e77b9da2776291c), dated 23 October 2026. The current remote `main` SHA matched the uploaded Git bundle during the audit. `git fsck --full` completed successfully.

## Verified observations
- 40 commits, including 10 merge commits and 30 non-merge commits (including the initial commit); 44 tracked files in baseline main.
- Main first-parent history: initial commit followed by ten PR merge commits. Seven surviving feature branches are ancestors of main, with no unique commits ahead of main. All ten PR head refs are present in the bundle.
- GitHub PR metadata confirms all ten PRs were merged; the review listing returned no formal review submissions for any of the ten. This does not establish whether informal reviews occurred.
- Baseline is documentation only: proposal, interview evidence, literature, comparisons, requirements, three architecture diagrams with editable Mermaid and SVG files, 11 static UI screens plus overview, verification plan, test cases, management plan, risk register and milestones. No executable application in baseline main.
- Branch protection and WIP settings have not been verified. No new repository changes were made during this audit.

## Individual Git history
| Contributor | Non-merge | Merge | Total |
|---|---:|---:|---:|
| Kanatuly Madi (WakaWakaren / Wakawakaren) | 16 | 4 | 20 |
| Makazhanov Danial (netizenda) | 14 | 6 | 20 |

## Historical traceability
| YouTrack ID | DIP label | Board assignee | GitHub PR author | PR |
|---|---|---|---|---|
| CSB-1 | DIP-1 | Danial | Danial | [#1](https://github.com/netizenda/car-service-booking-system/pull/1) |
| CSB-2 | DIP-2 | Madi | Madi | [#2](https://github.com/netizenda/car-service-booking-system/pull/2) |
| CSB-3 | DIP-3 | Danial | Madi | [#3](https://github.com/netizenda/car-service-booking-system/pull/3) |
| CSB-4 | DIP-4 | Danial | Danial | [#4](https://github.com/netizenda/car-service-booking-system/pull/4) |
| CSB-5 | DIP-5 | Danial | Danial | [#5](https://github.com/netizenda/car-service-booking-system/pull/5) |
| CSB-6 | DIP-6 | Danial | Danial | [#6](https://github.com/netizenda/car-service-booking-system/pull/6) |
| CSB-7 | DIP-7 | Madi | Madi | [#7](https://github.com/netizenda/car-service-booking-system/pull/7) |
| CSB-8 | DIP-8 | Madi | Madi | [#8](https://github.com/netizenda/car-service-booking-system/pull/8) |
| CSB-9 | DIP-9 | Madi | Madi | [#9](https://github.com/netizenda/car-service-booking-system/pull/9) |
| CSB-10 | DIP-10 | Danial | Danial | [#10](https://github.com/netizenda/car-service-booking-system/pull/10) |

CSB-3 is assigned to Danial on the supplied board screenshot, but its three non-merge commits and PR #3 are attributed to Madi. Report both observations rather than assuming ownership was changed. DIP labels in old PRs are not the same as the canonical CSB issue identifiers. PR #4 has no description; other PRs reference DIP labels in their bodies. Use actual CSB IDs and issue URLs for new work.

YouTrack: https://netizenda.youtrack.cloud/projects/CSB/issues. Direct access was not confirmed. Supplied full board screenshot shows ten historical tasks in Done and zero cards in Queue, Development, Review, Test and On test environment. This confirms board status only, not implementation or test completion.

Sources: supplied Git bundle; GitHub authenticated repository, commit, PR and review metadata; supplied YouTrack screenshots. GitHub contribution counts are not a measure of effort or proof of independent authorship.
