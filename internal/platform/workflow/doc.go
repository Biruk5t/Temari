// Package workflow is the orchestration engine directive v4.0 requires:
// "Business modules should not directly call each other when a workflow
// can orchestrate the process." Built on top of the existing Postgres
// outbox (unchanged) - registers named, ordered step-sequences keyed by
// trigger event type, e.g. student.registered -> [GenerateStudentID,
// CreateLibraryProfile, NotifyParent, AuditLog, AnalyticsEvent]. Each step
// independently idempotent and retryable. See
// docs/ARCHITECTURE_V4_REPLAN.md §8 for the design sketch. Not yet
// implemented - first real consumer is planned to be Admissions (§10,
// phase 4).
package workflow
