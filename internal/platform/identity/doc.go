// Package iam is the gatekeeper of the entire system: authentication (JWT
// issuance/refresh), role assignment, and permission validation. It owns
// users, roles, schools (already created, see migrations/002), and
// refresh_tokens. Every incoming request passes through this module's
// middleware before any other module's logic runs. See Technical
// Documentation §6.1 and §5.2 item 1. Built in Phase 2 (Strategic
// Implementation Plan, Days 4-7).
package identity
