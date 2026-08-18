// Package academic is the source of truth for "what happened in the
// classroom": student lifecycle, classes, timetables, attendance, and
// grades. Every state change publishes an outbox event for downstream
// consumers (notifications, ledger). See Technical Documentation §6.2 and
// §5.2 item 2. Built in Phase 3 (Strategic Implementation Plan, Days 8-14).
package academic
