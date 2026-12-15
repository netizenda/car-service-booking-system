# Proposed production booking design

This design targets Go/Gin and PostgreSQL. It is not the JSON-backed local demo. See SUPERVISOR_FEEDBACK.md for hours, reservation and status policy. Use transactional resource locking in consistent order, verify schedules under the same locking protocol, and enforce overlap constraints for active mechanic, bay and vehicle reservations in the database. The mechanic is provisionally reserved when a booking is created; administrative confirmation validates or atomically replaces assignment. A workshop must approve capacity, operating hours and cancellation rules before deployment.

```mermaid
erDiagram
  USER ||--o{ VEHICLE : owns
  USER ||--o{ BOOKING : requests
  VEHICLE ||--o{ BOOKING : receives
  SERVICE ||--o{ BOOKING : defines
  MECHANIC ||--o{ BOOKING : assigned
  BAY ||--o{ BOOKING : reserved
  MECHANIC ||--o{ SCHEDULE : has
  BAY ||--o{ RESOURCE_SCHEDULE : has
  BOOKING ||--o{ STATUS_EVENT : records
```

```mermaid
sequenceDiagram
  actor Customer
  participant API
  participant DB as PostgreSQL
  Customer->>API: POST booking (vehicle, service, slot)
  API->>API: Verify authentication and role
  API->>DB: Begin transaction, lock resources
  API->>DB: Validate ownership, duration, schedule and capacity
  alt Valid and no overlap
    API->>DB: Insert Pending booking and status event
    DB-->>API: Commit (constraints checked)
    API-->>Customer: 201 Created
  else Invalid or conflicting request
    API->>DB: Rollback
    API-->>Customer: 4xx (409 on conflict)
  end
```

Acceptance: simultaneous incompatible requests cannot both commit; adjacent intervals can commit; cancellation releases capacity; reschedule, if implemented, either atomically changes reservation or preserves the original. Service history derives from Completed bookings only. Separate tests must verify authorization and invalid transitions. No PostgreSQL execution evidence exists yet.
