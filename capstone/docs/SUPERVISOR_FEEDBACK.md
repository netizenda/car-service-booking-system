# Supervisor feedback action register

Source: Akbota Rakym, Supervisor Feedback, Defense 1. All items remain open until evidence is demonstrated. Target: before next consultation; actual date not supplied. Proposed ownership.

| Item | Area | Owner | Action / current status |
| --- | --- | --- | --- |
| 1 | Booking logic & capacity | Danial | Draft rules below; ERD/sequence, atomic DB implementation and tests still open. |
| 2 | Interview evidence | Madi | Repository includes interview-questions.md, interview-results.md and findings-summary.md; attach these anonymized records and map findings to FRs. Independent interview verification and supervisor acceptance remain open. |
| 3 | Competitive analysis | Danial | Verify each product and dated sources; replace aggregate table; open. |
| 4 | Acceptance criteria | Danial | Grouped criteria in MVP; expand per FR and verify in tests; open. |
| 5 | Architecture & data integrity | Danial | Proposed schema/sequence below; formal diagrams and implementation open; Madi reviews. |
| 6 | UX validation | Madi | Add empty/error/conflict states and cancel/reschedule journey; obtain actual usability observations. |
| 7 | Testing evidence | Madi | 47 existing planned cases; five local demo tests passed (see evidence/DEMO_STATUS.md), full production verification remains open. |
| 8 | GitHub & YouTrack | Madi | Baseline SHA and branch/card screenshots captured; actual workflow, review evidence and new links open. |
| 9 | Risks & milestones | Danial | Add owners, dates, triggers and actual milestone status; open. |

## Proposed booking rules
Proposed policy for team approval: one workshop, configurable opening hours, breaks and mechanic schedules. Use 15-minute candidate start increments and service duration stored at booking time; a pending booking provisionally reserves an eligible mechanic and compatible bay, confirmed booking retains the reservation. Admin may reassign only if the replacement resource is free. Store timestamps in UTC, display Asia/Almaty. Treat intervals as half-open [start,end); adjacent bookings are allowed. Pending/Confirmed/In Progress reserve capacity; Cancelled/Completed release it (actual completion and overruns require schedule reconciliation). Reject past slots, inactive services, outside hours/breaks, overlapping resources or same vehicle. Customers may cancel own Pending/Confirmed bookings at least 2 hours before start (proposed); admin handles exceptions with audit trail. Rescheduling is a later feature, with atomic replacement of reservation and unchanged original on failure. Database transaction revalidates ownership, schedules and duration, locks relevant resource rows in consistent order and inserts booking/reservations; PostgreSQL exclusion constraints on active time ranges protect mechanic, bay and vehicle against concurrent overlap. Conflict returns HTTP 409 without partial writes. Confirm only with valid assignment; assigned mechanic alone starts and completes; terminal states are immutable except separate audited correction. History derives from Completed bookings, not duplicate manual records.

Design sketch (not implemented): User 1—N Vehicle; Service 1—N Booking; Vehicle 1—N Booking; Booking N—1 Customer (ownership validated); Booking N—1 Mechanic; Booking N—1 Bay; Mechanic/Bay 1—N Schedule/Break; Booking 1—N StatusEvent. Booking stores start/end and duration/price snapshot, status and version. Sequence: Customer → API (JWT/ownership) → transaction (lock/recheck schedule + reservations) → insert Pending + status event → commit → 201; conflict → rollback → 409. Admin assignment/confirmation and mechanic transitions use authorization, current-status checks and transaction. Test TC-17/18 plus concurrent independent requests, adjacent intervals, break boundary, cancellation release and unauthorized ownership.
