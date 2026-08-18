// Package reporting is the shared query/aggregation engine backing the
// Reporting Service platform component. Domain modules (academic, finance,
// library, inventory) feed it; it does not own domain data itself. Not yet
// implemented - first consumer likely the Administrative Leakage Audit /
// revenue-leakage dashboards described in the original Founding Proposal
// §4, now reframed as a generic reporting capability rather than a
// payments-specific one.
package reporting
