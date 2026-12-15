# Local booking demonstration

This is a deliberately small executable **demonstration slice**, not the approved production MVP. It uses Go's standard HTTP library, browser HTML/JavaScript and local JSON persistence. The final React/TypeScript, Gin, PostgreSQL/GORM, JWT and Docker architecture remains planned. One seeded mechanic, one bay and two customer vehicles are used; admin confirmation retains the preassigned mechanic. The demo uses fixed local hours (09:00–18:00, 12:00–13:00 break, UTC+5) and a two-hour cancellation cutoff. These are team-approved design proposals only after review, not confirmed workshop policies. The server listens on loopback only. Never deploy these seeded accounts or use real personal data. No registration, multi-resource scheduling, editing vehicles/services, production authentication, rescheduling or PostgreSQL transaction is implemented.

## Run on Windows
Install Go 1.23 or newer if not already available. In the repository's `capstone/demo` directory:

```powershell
go version
go test -race -v ./...
# If Windows lacks GCC for the race detector, use go test -v ./...
go run .
```
Open http://127.0.0.1:8080. Password for all local test accounts: `demo-only`. Accounts: `customer`, `customer2`, `admin`, `mechanic`.

1. Sign in as customer. Choose tomorrow, Oil change, Find slots, choose a slot, Reserve.
2. Without refreshing slots, attempt Reserve again: the conflicting request is rejected. Refresh slots and verify the booked interval is no longer offered. Use customer2 to verify another customer cannot see the booking.
3. Sign in as admin, confirm the Pending booking (the sole mechanic is preassigned).
4. Sign in as mechanic, Start then Complete.
5. Sign in as customer and inspect completed service history. Use a fresh future booking to demonstrate cancellation and capacity release.
6. Stop the process with Ctrl+C. Restart and verify persisted bookings. To reset the demonstration, stop the server and delete only `capstone/demo/bookings.json`.

Automated test results are in `../docs/evidence/demo-tests.txt` (local Linux Go 1.23.2 run, 15 December 2026; five named tests, including concurrency, ownership, boundaries, status lifecycle, persistence, cancellation and HTTP authorization). They are not all 47 diploma test cases. Browser demo and execution on the students' machines should be verified separately. Do not commit local `bookings.json` or test credentials for any real service.
