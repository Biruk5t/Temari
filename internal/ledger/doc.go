// Package ledger (hash-chained Integrity Ledger) is DESCOPED per
// Engineering Directive v4.0 - see docs/ARCHITECTURE_V4_REPLAN.md §5 for
// the reasoning: it was justified specifically by the payments trust story,
// which no longer applies with Finance now manual-only.
//
// PENDING FOUNDER SIGN-OFF: recommended replacement is a conventional
// structured audit log at internal/platform/audit (no hash-chain
// machinery). Until that's confirmed, this package is left in place,
// unimplemented, rather than deleted - the original design in Technical
// Documentation §6.5/§11 is still fully valid and cheap to keep on the
// shelf if tamper-evidence turns out to matter for a non-financial reason
// (e.g. grade-integrity disputes).
package ledger
