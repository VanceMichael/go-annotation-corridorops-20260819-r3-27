package policy

import (
	"testing"
	"time"
)

func baseline() Context {
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	return Context{TenantID: "tenant-a", ResourceID: "resource-1", RelatedID: "tenant-a", ActorID: "technician-1", Status: "planned", RelatedStatus: "planned", Kind: "confined-space-entry", Region: "east", Method: "POST", Path: "/api/plans", Key: "key-1", PayloadHash: "0123456789abcdef0123456789abcdef", ExpectedHash: "0123456789abcdef0123456789abcdef", StartsAt: now.Add(time.Hour), EndsAt: now.Add(6 * time.Hour), Now: now, Deadline: now.Add(4 * time.Hour), ValidFrom: now.AddDate(-1, 0, 0), ValidUntil: now.AddDate(1, 0, 0), ExistingStarts: []time.Time{}, ExistingEnds: []time.Time{}, ExistingIDs: []string{}, Values: []int64{}, Labels: []string{}, Capacity: 100, Used: 20, Requested: 10, Budget: 1000, Cost: 100, Version: 2, ExpectedVersion: 2, Attempts: 1, MaxAttempts: 5, Confidence: 90, GasPPM: 40, WaterLevelCM: 150, RestMinutes: 720, PlannedMinutes: 480, Flags: map[string]bool{"window_confirmed": true, "access_slots_booked": true, "budget_reviewed": true, "risk_assessed": true, "inspection_valid": true, "insurance_valid": true, "medical_clearance": true, "plan_approved": true, "vehicle_reserved": true, "technician_complete": true, "vehicle_ready": true, "technician_checked_in": true, "entrypermit_active": true, "technician_on_site": true, "segment_isolated": true, "before_photo": true, "after_photo": true, "torque_record": true, "technician_signoff": true, "all_work_terminal": true, "deployment_released": true, "entrypermit_closed": true, "audit_complete": true, "business_written": true, "audit_written": true, "same_transaction": true, "cancel_propagates": true, "context_done": true, "poll_stopped": true, "inflight_joined": true, "operation_attempted": true, "resource_closed": true}, Metadata: map[string]string{"tenant": "tenant-a", "method": "POST", "path": "/api/plans", "key": "key-1", "count_region": "east", "audit_tenant": "tenant-a", "request_id": "request-1"}}
}

func expectAllowed(t *testing.T, result Result, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !result.Allowed {
		t.Fatalf("expected allowed, got %+v", result)
	}
}
func expectDenied(t *testing.T, result Result, err error, code string) {
	t.Helper()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.Allowed || result.Code != code {
		t.Fatalf("expected denial %s, got %+v", code, result)
	}
}

type checker struct {
	t    *testing.T
	code string
}

func check(t *testing.T) checker                    { return checker{t: t} }
func checkDenied(t *testing.T, code string) checker { return checker{t: t, code: code} }
func (c checker) allowed(result Result, err error)  { expectAllowed(c.t, result, err) }
func (c checker) denied(result Result, err error)   { expectDenied(c.t, result, err, c.code) }

func TestInspectionWindowSafetyRejectsCorridorLimit(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluateInspectionWindowIsSafe(ctx))
	ctx.GasPPM = 71
	checkDenied(t, "unsafe_environment").denied(EvaluateInspectionWindowIsSafe(ctx))
}
func TestInspectionWindowOverlapReportsConflictingIDs(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluateInspectionWindowDoesNotOverlap(ctx))
	ctx.ExistingStarts = []time.Time{ctx.StartsAt.Add(time.Minute)}
	ctx.ExistingEnds = []time.Time{ctx.EndsAt}
	ctx.ExistingIDs = []string{"window-2"}
	result, err := EvaluateInspectionWindowDoesNotOverlap(ctx)
	expectDenied(t, result, err, "window_conflict")
	if len(result.IDs) != 1 || result.IDs[0] != "window-2" {
		t.Fatalf("missing conflict: %+v", result)
	}
}
func TestPlanBudgetIncludesLineCosts(t *testing.T) {
	ctx := baseline()
	ctx.Values = []int64{300, 400}
	check(t).allowed(EvaluatePlanFitsBudget(ctx))
	ctx.Values = append(ctx.Values, 300)
	checkDenied(t, "budget_exceeded").denied(EvaluatePlanFitsBudget(ctx))
}
func TestAccessSlotCapacityAcceptsExactFit(t *testing.T) {
	ctx := baseline()
	ctx.Capacity = 30
	ctx.Used = 20
	ctx.Requested = 10
	check(t).allowed(EvaluateAccessSlotHasCapacity(ctx))
	ctx.Requested = 11
	checkDenied(t, "accessslot_full").denied(EvaluateAccessSlotHasCapacity(ctx))
}
func TestPlanApprovalRequiresAllPrerequisites(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluatePlanCanBeApproved(ctx))
	ctx.Flags["risk_assessed"] = false
	checkDenied(t, "plan_incomplete").denied(EvaluatePlanCanBeApproved(ctx))
}
func TestVehicleReservationChecksDocuments(t *testing.T) {
	ctx := baseline()
	ctx.Status = "available"
	check(t).allowed(EvaluateVehicleCanBeReserved(ctx))
	ctx.Flags["insurance_valid"] = false
	checkDenied(t, "vehicle_documents").denied(EvaluateVehicleCanBeReserved(ctx))
}
func TestTechnicianCertificationUsesHalfOpenValidity(t *testing.T) {
	ctx := baseline()
	ctx.Status = "valid"
	check(t).allowed(EvaluateTechnicianIsQualified(ctx))
	ctx.Now = ctx.ValidUntil
	checkDenied(t, "certification_outside_validity").denied(EvaluateTechnicianIsQualified(ctx))
}
func TestTechnicianRestUsesNightShiftMinimum(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluateTechnicianHasRested(ctx))
	ctx.Flags["night_shift"] = true
	ctx.RestMinutes = 719
	checkDenied(t, "technician_rest").denied(EvaluateTechnicianHasRested(ctx))
}
func TestTechnicianAssignmentsRejectOverlap(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluateTechnicianAssignmentsDoNotOverlap(ctx))
	ctx.ExistingStarts = []time.Time{ctx.StartsAt}
	ctx.ExistingEnds = []time.Time{ctx.EndsAt}
	ctx.ExistingIDs = []string{"deployment-2"}
	checkDenied(t, "technician_double_booked").denied(EvaluateTechnicianAssignmentsDoNotOverlap(ctx))
}
func TestEntryPermitSubmissionRequiresCompleteManifest(t *testing.T) {
	ctx := baseline()
	ctx.Status = "draft"
	check(t).allowed(EvaluateEntryPermitCanBeSubmitted(ctx))
	ctx.Flags["technician_complete"] = false
	checkDenied(t, "entrypermit_incomplete").denied(EvaluateEntryPermitCanBeSubmitted(ctx))
}
func TestEntryPermitActivationOnlyInsideWindow(t *testing.T) {
	ctx := baseline()
	ctx.Status = "approved"
	ctx.Now = ctx.StartsAt
	check(t).allowed(EvaluateEntryPermitCanBeActivated(ctx))
	ctx.Now = ctx.EndsAt
	checkDenied(t, "entrypermit_window").denied(EvaluateEntryPermitCanBeActivated(ctx))
}
func TestEntryPermitExpiryCannotExceedWindow(t *testing.T) {
	ctx := baseline()
	ctx.Deadline = ctx.EndsAt
	check(t).allowed(EvaluateEntryPermitExpiryIsBounded(ctx))
	ctx.Deadline = ctx.EndsAt.Add(time.Second)
	checkDenied(t, "entrypermit_expiry").denied(EvaluateEntryPermitExpiryIsBounded(ctx))
}
func TestDeploymentCapacityIncludesManifestLines(t *testing.T) {
	ctx := baseline()
	ctx.Values = []int64{30, 40}
	check(t).allowed(EvaluateDeploymentFitsVehicle(ctx))
	ctx.Values = append(ctx.Values, 1)
	checkDenied(t, "deployment_over_capacity").denied(EvaluateDeploymentFitsVehicle(ctx))
}
func TestDeploymentDepartureRejectsOtherIDs(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluateDeploymentDepartureIsUnique(ctx))
	ctx.ExistingIDs = []string{"deployment-2"}
	checkDenied(t, "duplicate_departure").denied(EvaluateDeploymentDepartureIsUnique(ctx))
}
func TestWorkStartRequiresIsolation(t *testing.T) {
	ctx := baseline()
	ctx.Status = "assigned"
	check(t).allowed(EvaluateInterventionCanStart(ctx))
	ctx.Flags["segment_isolated"] = false
	checkDenied(t, "work_preconditions").denied(EvaluateInterventionCanStart(ctx))
}
func TestWorkCompletionRequiresEvidence(t *testing.T) {
	ctx := baseline()
	ctx.Status = "awaiting_evidence"
	check(t).allowed(EvaluateInterventionCanComplete(ctx))
	ctx.Flags["torque_record"] = false
	checkDenied(t, "evidence_incomplete").denied(EvaluateInterventionCanComplete(ctx))
}
func TestEvidenceChecksumRejectsDuplicate(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluateEvidenceChecksumIsUnique(ctx))
	ctx.Labels = []string{ctx.PayloadHash}
	ctx.ExistingIDs = []string{"evidence-2"}
	checkDenied(t, "evidence_duplicate").denied(EvaluateEvidenceChecksumIsUnique(ctx))
}
func TestPlanCloseRequiresTerminalDependencies(t *testing.T) {
	ctx := baseline()
	ctx.Status = "in_progress"
	check(t).allowed(EvaluatePlanCanClose(ctx))
	ctx.Flags["deployment_released"] = false
	checkDenied(t, "plan_open_dependencies").denied(EvaluatePlanCanClose(ctx))
}
func TestIdempotencyScopeIncludesTenantMethodAndPath(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluateIdempotencyScopeMatches(ctx))
	ctx.Metadata["path"] = "/api/entry_permits"
	checkDenied(t, "idempotency_scope_mismatch").denied(EvaluateIdempotencyScopeMatches(ctx))
}
func TestOptimisticVersionRejectsStaleWriter(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluateOptimisticVersionMatches(ctx))
	ctx.ExpectedVersion--
	checkDenied(t, "version_conflict").denied(EvaluateOptimisticVersionMatches(ctx))
}
func TestOutboxRetryStopsAtMaximum(t *testing.T) {
	ctx := baseline()
	ctx.Now = ctx.Deadline
	check(t).allowed(EvaluateOutboxRetryIsDue(ctx))
	ctx.Attempts = ctx.MaxAttempts
	checkDenied(t, "permanent_failure").denied(EvaluateOutboxRetryIsDue(ctx))
}
func TestRetryOnlyReturnsUncommittedSteps(t *testing.T) {
	ctx := baseline()
	ctx.Metadata = map[string]string{"reserve": "committed"}
	result, err := EvaluateRetryDoesNotRepeatCommittedStep(ctx)
	expectAllowed(t, result, err)
	if len(result.IDs) != 2 || result.IDs[0] != "notify" {
		t.Fatalf("unexpected pending steps: %+v", result.IDs)
	}
}
func TestQueryCountRequiresSameFilters(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluateQueryFilterAndCountMatch(ctx))
	ctx.Metadata["count_region"] = "west"
	checkDenied(t, "query_filter_mismatch").denied(EvaluateQueryFilterAndCountMatch(ctx))
}
func TestBatchReturnsFailedItemIDs(t *testing.T) {
	ctx := baseline()
	ctx.ExistingIDs = []string{"a", "b", "c"}
	ctx.Labels = []string{"ok", "failed", "ok"}
	result, err := EvaluateBatchReportsPartialFailure(ctx)
	expectAllowed(t, result, err)
	if result.Code != "partial_failure" || len(result.IDs) != 1 || result.IDs[0] != "b" {
		t.Fatalf("unexpected batch result: %+v", result)
	}
}
func TestAuditMustShareBusinessTransaction(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluateAuditBelongsToTransaction(ctx))
	ctx.Flags["same_transaction"] = false
	checkDenied(t, "audit_atomicity").denied(EvaluateAuditBelongsToTransaction(ctx))
}
func TestAuditSequenceIsStrictlyIncreasing(t *testing.T) {
	ctx := baseline()
	ctx.Values = []int64{1, 2, 3}
	ctx.ExistingIDs = []string{"a", "b", "c"}
	check(t).allowed(EvaluateAuditSequenceIsStable(ctx))
	ctx.Values[2] = 2
	checkDenied(t, "audit_order").denied(EvaluateAuditSequenceIsStable(ctx))
}
func TestTenantBoundaryRejectsMixedResults(t *testing.T) {
	ctx := baseline()
	ctx.Labels = []string{"tenant-a", "tenant-a"}
	check(t).allowed(EvaluateTenantBoundaryIsPreserved(ctx))
	ctx.Labels[1] = "tenant-b"
	checkDenied(t, "tenant_boundary").denied(EvaluateTenantBoundaryIsPreserved(ctx))
}
func TestContextDeadlineRequiresCancellationPropagation(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluateContextDeadlineIsForwarded(ctx))
	ctx.Flags["cancel_propagates"] = false
	checkDenied(t, "cancel_not_forwarded").denied(EvaluateContextDeadlineIsForwarded(ctx))
}
func TestRepositoryResultClonesSlicesAndMaps(t *testing.T) {
	ctx := baseline()
	ctx.ExistingIDs = []string{"first", "second"}
	check(t).allowed(EvaluateRepositoryResultIsIsolated(ctx))
	if ctx.ExistingIDs[0] != "first" {
		t.Fatalf("caller input mutated: %+v", ctx.ExistingIDs)
	}
}
func TestRecoveredMetadataAddsDefaults(t *testing.T) {
	ctx := baseline()
	ctx.Metadata = map[string]string{}
	result, err := EvaluateRecoveredMetadataIsInitialized(ctx)
	expectAllowed(t, result, err)
	if len(result.IDs) != 3 {
		t.Fatalf("missing defaults: %+v", result)
	}
}
func TestWorkerCancellationJoinsInflightWork(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluateWorkerStopsOnCancellation(ctx))
	ctx.Flags["inflight_joined"] = false
	checkDenied(t, "worker_shutdown_incomplete").denied(EvaluateWorkerStopsOnCancellation(ctx))
}
func TestResourceReleaseReturnsCloseFailure(t *testing.T) {
	ctx := baseline()
	check(t).allowed(EvaluateResourceReleaseIsReported(ctx))
	ctx.Flags["close_failed"] = true
	checkDenied(t, "close_error_lost").denied(EvaluateResourceReleaseIsReported(ctx))
}
func TestDeploymentPriorityUsesIDTieBreak(t *testing.T) {
	ctx := baseline()
	ctx.Values = []int64{5, 8, 8}
	ctx.ExistingIDs = []string{"z", "b", "a"}
	result, err := EvaluateDeploymentPriorityIsStable(ctx)
	expectAllowed(t, result, err)
	if result.IDs[0] != "a" || result.IDs[1] != "b" {
		t.Fatalf("unstable order: %+v", result.IDs)
	}
}
