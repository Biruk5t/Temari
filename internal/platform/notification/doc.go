// Package notifications is the async outbox consumer: polls
// notifications.outbox (Postgres transactional outbox, not Kafka - see
// Technical Documentation §5.5), renders Amharic/English message
// templates, and dispatches via Telegram (primary) or SMS (fallback).
// Loss-tolerant by design - a Telegram outage backs off and retries, it
// never blocks academic or finance flows. Built in Phase 4 (Strategic
// Implementation Plan, Days 15-20).
package notification
