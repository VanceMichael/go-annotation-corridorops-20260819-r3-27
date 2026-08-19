package store

import (
	"context"
	"corridorops/internal/domain/accessslot"
	"corridorops/internal/fault"
	"corridorops/internal/platform/page"
	"path/filepath"
	"testing"
	"time"
)

func TestAccessSlotRepositoryPersistsAndUpdatesWithOptimisticVersion(t *testing.T) {
	ctx := context.Background()
	db := newTestDatabase(t)
	repo := NewAccessSlotRepository(db)
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	value := accessslot.AccessSlot{ID: "accessslot-1", TenantID: "tenant-a", CorridorID: "corridor-1", SegmentID: "segment-1", WindowID: "window-1", StartsAt: now.Add(time.Hour), EndsAt: now.Add(3 * time.Hour), Capacity: 2, Used: 0, Status: accessslot.StatusOpen, Version: 1, CreatedAt: now, UpdatedAt: now}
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
	transitioned, err := loaded.WithStatus(accessslot.StatusHeld, now.Add(time.Minute))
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
	if updated.Status != accessslot.StatusHeld || updated.Version != 2 {
		t.Fatalf("update not persisted: %+v", updated)
	}
	if err := repo.Update(ctx, transitioned, loaded.Version); !fault.IsCode(err, fault.CodeConflict) {
		t.Fatalf("stale update should conflict, got %v", err)
	}
}

func TestAccessSlotRepositoryFiltersTenantStatusAndPaginates(t *testing.T) {
	ctx := context.Background()
	db := newTestDatabase(t)
	repo := NewAccessSlotRepository(db)
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	makeValue := func(id, tenant string, status accessslot.Status, offset int) accessslot.AccessSlot {
		return accessslot.AccessSlot{ID: id, TenantID: tenant, CorridorID: "corridor-1", SegmentID: "segment-1", WindowID: "window-1", StartsAt: now.Add(time.Hour), EndsAt: now.Add(3 * time.Hour), Capacity: 2, Used: 0, Status: status, Version: 1, CreatedAt: now.Add(time.Duration(offset) * time.Minute), UpdatedAt: now.Add(time.Duration(offset) * time.Minute)}
	}
	fixtures := []accessslot.AccessSlot{makeValue("accessslot-1", "tenant-a", accessslot.StatusOpen, 1), makeValue("accessslot-2", "tenant-a", accessslot.StatusOpen, 2), makeValue("accessslot-3", "tenant-a", accessslot.StatusHeld, 3), makeValue("accessslot-4", "tenant-b", accessslot.StatusOpen, 4)}
	for _, fixture := range fixtures {
		if err := repo.Create(ctx, fixture); err != nil {
			t.Fatalf("create %s: %v", fixture.ID, err)
		}
	}
	result, err := repo.List(ctx, "tenant-a", string(accessslot.StatusOpen), page.Request{Limit: 1, Offset: 0, Sort: "updated_at", Desc: true})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if result.Total != 2 || len(result.Items) != 1 || result.Items[0].ID != "accessslot-2" {
		t.Fatalf("unexpected first page: %+v", result)
	}
	second, err := repo.List(ctx, "tenant-a", string(accessslot.StatusOpen), page.Request{Limit: 1, Offset: 1, Sort: "updated_at", Desc: true})
	if err != nil {
		t.Fatalf("second page: %v", err)
	}
	if second.Total != 2 || len(second.Items) != 1 || second.Items[0].ID != "accessslot-1" {
		t.Fatalf("unexpected second page: %+v", second)
	}
	if _, err := repo.Get(ctx, "tenant-b", "accessslot-1"); !fault.IsCode(err, fault.CodeNotFound) {
		t.Fatalf("cross-tenant get should not find record: %v", err)
	}
}

func TestAccessSlotRepositorySurvivesDatabaseRestart(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "restart.db")
	now := time.Date(2026, 8, 18, 9, 0, 0, 0, time.UTC)
	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	repo := NewAccessSlotRepository(db)
	value := accessslot.AccessSlot{ID: "accessslot-restart", TenantID: "tenant-a", CorridorID: "corridor-1", SegmentID: "segment-1", WindowID: "window-1", StartsAt: now.Add(time.Hour), EndsAt: now.Add(3 * time.Hour), Capacity: 2, Used: 0, Status: accessslot.StatusOpen, Version: 1, CreatedAt: now, UpdatedAt: now}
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
	loaded, err := NewAccessSlotRepository(reopened).Get(ctx, "tenant-a", value.ID)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.ID != value.ID || loaded.Version != 1 {
		t.Fatalf("restart lost value: %+v", loaded)
	}
}
