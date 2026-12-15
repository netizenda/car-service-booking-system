# Project Charter

Development of a Web-Based Car Service Booking and Operations Management System

Team: Kanatuly Madi and Makazhanov Danial, SE-2419. Track B selected for this assignment; instructor acceptance not yet recorded.

## Problem statement
Car-service workshops that rely on calls, WhatsApp, spreadsheets and paper records face unclear availability, double bookings, fragmented vehicle histories and inconsistent status updates. Four interviews reported on 22 October 2026 (two car owners, one mechanic and one administrator) identified the need for visible slots, transparent service information and coordinated workflows. The repository includes the interview questionnaire, reported anonymized answers and findings summary.

## Stakeholders
Customers: self-booking, status and own vehicle history; mechanics: assigned jobs and daily schedules; workshop administrator: services, schedules, capacity and booking decisions; project team: implementation, testing and documentation; capstone instructor: CLO1/CLO3 assessment; diploma supervisor Akbota Rakym: design and implementation feedback. Customers and staff should validate key flows; instructors/supervisor review evidence at checkpoints.

## Objectives
Deliver a secure web application that supports customer booking, administrator confirmation and mechanic assignment, service execution, and completed service history. Establish traceable GitHub/YouTrack governance and measurable acceptance criteria. Preserve the selected React/TypeScript/Tailwind, Go/Gin, PostgreSQL/GORM, REST/JSON, JWT and Docker Compose architecture.

## Scope boundaries
In scope: one workshop, role-based access, vehicle and service management, availability and conflict prevention, booking and cancellation, administrator scheduling/assignment, mechanic workflow and completed service history. Out of initial MVP: payments, inventory, multi-location support, advanced analytics, automated reminders and multimedia. Lower-priority rescheduling, comments, mileage and vehicle deletion are deferred from the first increment, not removed from diploma scope.

## Success criteria
Team agrees on charter and MVP before development; instructor acceptance is recorded when obtained. Repository and YouTrack are accessible to both students; each contributes at least one meaningful linked commit/task update. All first-increment must-have flows work end to end with no critical defect; two simultaneous incompatible requests cannot both succeed; role/ownership tests pass; completed bookings alone appear in correct history. Baseline SHA, date, file links and task evidence allow an assessor to reproduce the starting state. Full MVP acceptance requires all retained Must Have requirements to pass.
