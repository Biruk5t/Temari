// Package payment is DESCOPED from the active build per Engineering
// Directive v4.0: TemariLink is a SaaS SMS, not an EdFinTech platform, for
// the foreseeable future. No payment gateway, bank API, wallet, or card
// processing work happens here.
//
// This package is kept as an explicit, named extension point (the
// directive's own Extensibility section lists "Payment Gateway" and "Bank
// Integrations" as intentional future plug-ins), not deleted. It contains
// no logic - nothing needs to be un-built.
//
// See docs/ARCHITECTURE_V4_REPLAN.md §3 for the full reasoning, and the
// original Technical Documentation §6.4/§10 for the fully-specified design
// this would resume from if/when payments are reintroduced.
package payment
