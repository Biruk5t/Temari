// Package finance - SCOPE REDUCED per Engineering Directive v4.0: manual
// payment recording only. A bursar records that a fee was paid (by
// whatever means, outside this system) against fee_structures/invoices;
// there is no gateway, no bank webhook, no automated reconciliation. The
// original non-custodial gateway design (Technical Documentation
// §6.3/§6.4/§10) remains valid as a future extension - see internal/payment
// - just not part of the active build. Not yet implemented - phase 5 per
// docs/ARCHITECTURE_V4_REPLAN.md §10.
package finance
