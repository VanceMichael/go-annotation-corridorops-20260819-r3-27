package store

import (
	"context"
	"corridorops/internal/domain/entrypermit"
	"corridorops/internal/fault"
	"corridorops/internal/platform/page"
	"path/filepath"
	"testing"
	"time"
)

func TestEntryPermitRepositoryPersistsAndUpdatesWithOptimisticVersion(t *testing.T) {
	ctx := context.Background()
	db := newTestDatabase(t)
	repo := NewEntryPermitRepository(db)
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := entrypermit.EntryPermit{ID: "entrypermit-1", TenantID: "tenant-a", PlanID: "plan-1", VehicleID: "vehicle-1", WindowID: "window-1", RequestedBy: "planner-1", ExpiresAt: now.Add(8 * time.Hour), Status: entrypermit.StatusDraft, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := repo.Create(ctx, value); err != nil {
		t.Fatalf("create: %v", err)
	}
	loaded, err := repo.Get(ctx, "tenant-a", value.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if loaded.ID != value.ID || loaded.TenantID != "tenant-a" || loaded.Version != 1 {
		t.Fatalf("unexpected loaded value: %+v", loaded)
	}
	transitioned, err := loaded.WithStatus(entrypermit.StatusSubmitted, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("transition: %v", err)
	}
	if err := repo.Update(ctx, transitioned, loaded.Version); err != nil {
		t.Fatalf("update: %v", err)
	}
	updated, err := repo.Get(ctx, "tenant-a", value.ID)
	if err != nil {
		t.Fatalf("get updated: %v", err)
	}
	if updated.Status != entrypermit.StatusSubmitted || updated.Version != 2 {
		t.Fatalf("update not persisted: %+v", updated)
	}
	if err := repo.Update(ctx, transitioned, loaded.Version); !fault.IsCode(err, fault.CodeConflict) {
		t.Fatalf("stale update should conflict, got %v", err)
	}
}

func TestEntryPermitRepositoryFiltersTenantStatusAndPaginates(t *testing.T) {
	ctx := context.Background()
	db := newTestDatabase(t)
	repo := NewEntryPermitRepository(db)
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	makeValue := func(id, tenant string, status entrypermit.Status, offset int) entrypermit.EntryPermit {
		return entrypermit.EntryPermit{ID: id, TenantID: tenant, PlanID: "plan-1", VehicleID: "vehicle-1", WindowID: "window-1", RequestedBy: "planner-1", ExpiresAt: now.Add(8 * time.Hour), Status: status, Version: 1, CreatedAt: now.Add(time.Duration(offset) * time.Minute), UpdatedAt: now.Add(time.Duration(offset) * time.Minute)}
	}
	fixtures := []entrypermit.EntryPermit{makeValue("entrypermit-1", "tenant-a", entrypermit.StatusDraft, 1), makeValue("entrypermit-2", "tenant-a", entrypermit.StatusDraft, 2), makeValue("entrypermit-3", "tenant-a", entrypermit.StatusSubmitted, 3), makeValue("entrypermit-4", "tenant-b", entrypermit.StatusDraft, 4)}
	for _, fixture := range fixtures {
		if err := repo.Create(ctx, fixture); err != nil {
			t.Fatalf("create %s: %v", fixture.ID, err)
		}
	}
	result, err := repo.List(ctx, "tenant-a", string(entrypermit.StatusDraft), page.Request{Limit: 1, Offset: 0, Sort: "updated_at", Desc: true})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if result.Total != 2 || len(result.Items) != 1 || result.Items[0].ID != "entrypermit-2" {
		t.Fatalf("unexpected first page: %+v", result)
	}
	second, err := repo.List(ctx, "tenant-a", string(entrypermit.StatusDraft), page.Request{Limit: 1, Offset: 1, Sort: "updated_at", Desc: true})
	if err != nil {
		t.Fatalf("second page: %v", err)
	}
	if second.Total != 2 || len(second.Items) != 1 || second.Items[0].ID != "entrypermit-1" {
		t.Fatalf("unexpected second page: %+v", second)
	}
	if _, err := repo.Get(ctx, "tenant-b", "entrypermit-1"); !fault.IsCode(err, fault.CodeNotFound) {
		t.Fatalf("cross-tenant get should not find record: %v", err)
	}
}

func TestEntryPermitRepositorySurvivesDatabaseRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "restart.db")
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	repo := NewEntryPermitRepository(db)
	value := entrypermit.EntryPermit{ID: "entrypermit-restart", TenantID: "tenant-a", PlanID: "plan-1", VehicleID: "vehicle-1", WindowID: "window-1", RequestedBy: "planner-1", ExpiresAt: now.Add(8 * time.Hour), Status: entrypermit.StatusDraft, Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := repo.Create(ctx, value); err != nil {
		t.Fatal(err)
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopened, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()
	loaded, err := NewEntryPermitRepository(reopened).Get(ctx, "tenant-a", value.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ID != value.ID || loaded.Version != 1 {
		t.Fatalf("restart lost value: %+v", loaded)
	}
}
