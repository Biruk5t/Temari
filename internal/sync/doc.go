// Package sync is the arbiter of truth between offline teacher devices and
// the server: processes bulk uploads from the Teacher PWA, detects
// conflicts (e.g. admin edited attendance while the teacher was offline),
// and applies deterministic resolution rules - latest-timestamp-wins for
// attendance, hard conflict (never silently overwrite) for grades. See
// Technical Documentation §5.2 item 7 and §9.3. Built alongside the
// Teacher PWA in Phase 3 (Strategic Implementation Plan, Days 8-14).
package sync
