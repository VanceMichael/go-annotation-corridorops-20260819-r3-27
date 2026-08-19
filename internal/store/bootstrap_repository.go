package store

import (
	"context"
	"database/sql"
	"encoding/json"

	"corridorops/internal/domain/corridor"
	"corridorops/internal/domain/segment"
	"corridorops/internal/domain/vehicle"
	"corridorops/internal/fault"
)

type BootstrapSeed struct {
	Corridor *corridor.Corridor
	Segments []segment.Segment
	Vehicles []vehicle.Vehicle
}

func (database *Database) PersistBootstrap(ctx context.Context, seed BootstrapSeed) error {
	if seed.Corridor != nil {
		if err := seed.Corridor.Validate(); err != nil {
			return err
		}
	}
	for _, value := range seed.Segments {
		if err := value.Validate(); err != nil {
			return err
		}
	}
	for _, value := range seed.Vehicles {
		if err := value.Validate(); err != nil {
			return err
		}
	}
	return database.WithTx(ctx, func(tx *sql.Tx) error {
		if seed.Corridor != nil {
			raw, err := json.Marshal(seed.Corridor)
			if err != nil {
				return fault.Wrap(fault.CodeInternal, "bootstrap.persist", "encode corridor", err)
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO corridors(id,tenant_id,data_json,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, seed.Corridor.ID, seed.Corridor.TenantID, raw, seed.Corridor.Status, seed.Corridor.Version, utc(seed.Corridor.CreatedAt), utc(seed.Corridor.UpdatedAt)); err != nil {
				return fault.Wrap(fault.CodeConflict, "bootstrap.persist", "insert corridor", err)
			}
		}
		for _, value := range seed.Segments {
			raw, err := json.Marshal(value)
			if err != nil {
				return fault.Wrap(fault.CodeInternal, "bootstrap.persist", "encode segment", err)
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO segments(id,tenant_id,data_json,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, value.ID, value.TenantID, raw, value.Status, value.Version, utc(value.CreatedAt), utc(value.UpdatedAt)); err != nil {
				return fault.Wrap(fault.CodeConflict, "bootstrap.persist", "insert segment", err)
			}
		}
		for _, value := range seed.Vehicles {
			raw, err := json.Marshal(value)
			if err != nil {
				return fault.Wrap(fault.CodeInternal, "bootstrap.persist", "encode vehicle", err)
			}
			if _, err := tx.ExecContext(ctx, `INSERT INTO vehicles(id,tenant_id,data_json,status,version,created_at,updated_at) VALUES(?,?,?,?,?,?,?)`, value.ID, value.TenantID, raw, value.Status, value.Version, utc(value.CreatedAt), utc(value.UpdatedAt)); err != nil {
				return fault.Wrap(fault.CodeConflict, "bootstrap.persist", "insert vehicle", err)
			}
		}
		return nil
	})
}
