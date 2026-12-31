// Package relationships checks how Who's On First (WOF) documents refer to
// each other. A document can be valid on its own but disagree with another
// document. For example, if A says B replaced it, B may not list A among
// the records it replaced.
//
// # What the collection tells us
//
// [Validate] reads the principal documents from all supplied sources together.
// It skips alternate geometries and editor backups. It keeps each copy of an
// ID, where it came from, and what it declared. Choosing one copy up front
// would hide disagreements. A missing reference means “not found in these
// sources”, not necessarily “does not exist”.
//
// A direct parent (wof:parent_id), a chain of places (wof:hierarchy), and a
// list of memberships (wof:belongsto) answer different questions. A place can
// have several chains. The validator compares them separately rather than
// combining parts of different chains into a place that was never declared.
//
// Supersession describes change over time, not geographic containment.
// Several records can replace one record. Use [LineageRule] only for types
// whose records share an external identifier and have additional constraints.
// An unknown current status (mz:is_current = -1) is neither a claim that a
// record is current nor evidence that it is inactive.
//
// # From evidence to edits
//
//	iterator sources
//	       |
//	   Validate  (read only)
//	       |
//	   Validation
//	       +-- Report ------> findings for review
//	       +-- PlanFixes ---> proposed corrections
//	                                |
//	                         Apply (optional)
//	                                |
//	                         Validate again
//
// [Validation.Report] and [Validation.PlanFixes] use the same evidence.
// Selecting one check filters the results, not the evidence used to decide
// whether a change is safe. Each [Finding] identifies the source document.
// Repairable means the evidence supports a specific edit. Controlled means
// an editor protects a relevant property. A finding can be both.
//
// Planning never writes. It can propose adding unambiguous missing hierarchy
// entries or changing a demonstrably stale current flag from 1 to 0. It does
// not replace conflicting hierarchy values or invent reciprocal links.
// [Options] controls interpretation; permission to include controlled edits
// is a separate argument to [Validation.PlanFixes].
//
// [Apply] writes only unfiltered local repo:// files (query filters can hide
// duplicates, competing successors, or cycles). It checks the target and
// supporting documents against the versions read during validation. Files are
// replaced individually, not as a transaction. If a write fails, earlier changes
// remain in place. Run [Validate] again to see the collection as it now stands.
package relationships
