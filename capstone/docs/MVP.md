# Agreed MVP — team planning baseline

First demo increment: seeded users/services/mechanics, customer booking → admin confirmation → assigned mechanic completion → service history; conflict and authorization negative tests. Full MVP retains all pre-defense Must Have FRs.

| ID | Feature | Requirements | Priority | Definition of Done |
| --- | --- | --- | --- | --- |
| MVP-01 | Authentication and RBAC | FR-01–03 | Must | Unique customer account, hashed password, valid login; unauthorized role/token rejected. |
| MVP-02 | Vehicle records | FR-04–06 | Must | Owner creates, views and edits own vehicles; other customers cannot read/update them. |
| MVP-03 | Service catalogue | FR-08–09 | Must | Customer sees active service price/duration; admin creates/edits service; customer cannot modify catalogue. |
| MVP-04 | Availability and booking | FR-10–12 | Must | Valid owned vehicle and active service; duration-aware available slots; conflicting concurrent requests rejected atomically. |
| MVP-05 | Booking visibility and cancellation | FR-14–16 | Must | Owner sees own list/details; eligible future booking cancels and frees reservation; completed booking cannot cancel. |
| MVP-06 | Admin operations | FR-19, 27–32 | Must | Admin views/manages bookings, users and mechanics, assigns eligible mechanic and confirms; daily schedule reflects assignments. |
| MVP-07 | Mechanic workflow | FR-18, 20–23 | Must | Only assigned mechanic sees/starts/completes assigned job; invalid transitions rejected; daily jobs filtered by date. |
| MVP-08 | Vehicle service history | FR-25 | Must | Completed booking appears once for correct vehicle/owner; cancelled or incomplete bookings excluded. |
| MVP-09 | Secondary capabilities | FR-07, 13, 17, 24, 26, 33 | Should / later | Vehicle deletion, comments, reschedule, mileage and basic statistics follow the core workflow. |
| MVP-10 | Extensions | FR-34–36; inventory, multi-site | Could / Won’t v1 | Reminders, multimedia, payments and enterprise features deferred to avoid scope creep. |

## Booking policy
Proposed policy for team approval: one workshop, configurable opening hours, breaks and mechanic schedules. Use 15-minute candidate start increments and service duration stored at booking time; a pending booking provisionally reserves an eligible mechanic and compatible bay, confirmed booking retains the reservation. Admin may reassign only if the replacement resource is free. Store timestamps in UTC, display Asia/Almaty. Treat intervals as half-open [start,end); adjacent bookings are allowed. Pending/Confirmed/In Progress reserve capacity; Cancelled/Completed release it (actual completion and overruns require schedule reconciliation). Reject past slots, inactive services, outside hours/breaks, overlapping resources or same vehicle. Customers may cancel own Pending/Confirmed bookings at least 2 hours before start (proposed); admin handles exceptions with audit trail. Rescheduling is a later feature, with atomic replacement of reservation and unchanged original on failure. Database transaction revalidates ownership, schedules and duration, locks relevant resource rows in consistent order and inserts booking/reservations; PostgreSQL exclusion constraints on active time ranges protect mechanic, bay and vehicle against concurrent overlap. Conflict returns HTTP 409 without partial writes. Confirm only with valid assignment; assigned mechanic alone starts and completes; terminal states are immutable except separate audited correction. History derives from Completed bookings, not duplicate manual records.

## Data integrity design
Design sketch (not implemented): User 1—N Vehicle; Service 1—N Booking; Vehicle 1—N Booking; Booking N—1 Customer (ownership validated); Booking N—1 Mechanic; Booking N—1 Bay; Mechanic/Bay 1—N Schedule/Break; Booking 1—N StatusEvent. Booking stores start/end and duration/price snapshot, status and version. Sequence: Customer → API (JWT/ownership) → transaction (lock/recheck schedule + reservations) → insert Pending + status event → commit → 201; conflict → rollback → 409. Admin assignment/confirmation and mechanic transitions use authorization, current-status checks and transaction. Test TC-17/18 plus concurrent independent requests, adjacent intervals, break boundary, cancellation release and unauthorized ownership.

## Local demonstration status
The separate `capstone/demo/` prototype uses Go standard HTTP, plain browser JavaScript and JSON storage. Five local tests passed; see [evidence](evidence/DEMO_STATUS.md). Full Must Have requirements and production architecture remain open.
