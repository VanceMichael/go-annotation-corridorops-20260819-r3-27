package application

import (
	"context"
	"corridorops/internal/domain/corridor"
	"corridorops/internal/domain/segment"
	"corridorops/internal/domain/vehicle"
	"corridorops/internal/platform/identity"
	"corridorops/internal/platform/page"
	"corridorops/internal/store"
	"time"
)

func Bootstrap(ctx context.Context, db *store.Database, ids identity.Generator, tenant string, now time.Time) error {
	corridors := store.NewCorridorRepository(db)
	list, err := corridors.List(ctx, tenant, "", page.Request{Limit: 200, Sort: "id"})
	if err != nil {
		return err
	}
	var seed store.BootstrapSeed
	var corridorID string
	if len(list.Items) == 0 {
		value := corridor.Corridor{ID: ids.New("corridor"), TenantID: tenant, Name: "East River Utility Corridor", Timezone: "Asia/Shanghai", District: "east-river", LengthMeters: 420, Status: corridor.StatusActive, Version: 1, CreatedAt: now, UpdatedAt: now}
		seed.Corridor = &value
		corridorID = value.ID
	} else {
		corridorID = list.Items[0].ID
	}
	existingSegments, err := store.NewSegmentRepository(db).List(ctx, tenant, "", page.Request{Limit: 200, Sort: "id"})
	if err != nil {
		return err
	}
	segmentCodes := make(map[string]struct{}, len(existingSegments.Items))
	for _, value := range existingSegments.Items {
		segmentCodes[value.Code] = struct{}{}
	}
	for i, code := range []string{"ES-A01", "ES-A02", "ES-B01", "ES-B02"} {
		if _, ok := segmentCodes[code]; !ok {
			seed.Segments = append(seed.Segments, segment.Segment{ID: ids.New("segment"), TenantID: tenant, CorridorID: corridorID, Code: code, RiskScore: 8000 + i*500, LastServiceAt: now.AddDate(0, -2, 0), Status: segment.StatusAvailable, Version: 1, CreatedAt: now, UpdatedAt: now})
		}
	}
	existingVehicles, err := store.NewVehicleRepository(db).List(ctx, tenant, "", page.Request{Limit: 200, Sort: "id"})
	if err != nil {
		return err
	}
	vehicleNames := make(map[string]struct{}, len(existingVehicles.Items))
	for _, value := range existingVehicles.Items {
		vehicleNames[value.Name] = struct{}{}
	}
	for _, item := range []struct {
		name         string
		seats, cargo int
	}{{"Inspection Van 7", 18, 12000}, {"Emergency Carrier 3", 12, 8000}} {
		if _, ok := vehicleNames[item.name]; !ok {
			seed.Vehicles = append(seed.Vehicles, vehicle.Vehicle{ID: ids.New("vehicle"), TenantID: tenant, Name: item.name, Depot: "East Depot", PersonnelCapacity: item.seats, EquipmentCapacityKG: item.cargo, InspectionDue: now.AddDate(1, 0, 0), Status: vehicle.StatusAvailable, Version: 1, CreatedAt: now, UpdatedAt: now})
		}
	}
	return db.PersistBootstrap(ctx, seed)
}

func pageRequest() page.Request { return page.Request{Limit: 1, Sort: "id"} }
