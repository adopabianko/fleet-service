package db

import (
	"context"

	"github.com/adopabianko/fleet-service/internal/domain/vehicle"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresVehicleRepository struct {
	db *pgxpool.Pool
}

func NewPostgresVehicleRepository(db *pgxpool.Pool) *PostgresVehicleRepository {
	return &PostgresVehicleRepository{db: db}
}

func (r *PostgresVehicleRepository) Insert(ctx context.Context, v vehicle.Location) error {
	_, err := r.db.Exec(ctx, `INSERT INTO vehicle_locations (vehicle_id, latitude, longitude, timestamp)
        VALUES ($1,$2,$3,$4)`, v.VehicleID, v.Latitude, v.Longitude, v.Timestamp)
	return err
}

func (r *PostgresVehicleRepository) GetLast(ctx context.Context, id string) (*vehicle.Location, error) {
	row := r.db.QueryRow(ctx, `SELECT vehicle_id, latitude, longitude, timestamp FROM vehicle_locations
        WHERE vehicle_id=$1 ORDER BY timestamp DESC LIMIT 1`, id)
	var loc vehicle.Location
	if err := row.Scan(&loc.VehicleID, &loc.Latitude, &loc.Longitude, &loc.Timestamp); err != nil {
		return nil, err
	}
	return &loc, nil
}

func (r *PostgresVehicleRepository) GetHistory(ctx context.Context, vehicleID string, start, end int64) ([]vehicle.Location, error) {
	rows, err := r.db.Query(ctx, `SELECT vehicle_id, latitude, longitude, timestamp FROM vehicle_locations
        WHERE vehicle_id=$1 AND timestamp >= $2 AND timestamp <= $3 ORDER BY timestamp ASC`, vehicleID, start, end)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var res []vehicle.Location
	for rows.Next() {
		var v vehicle.Location
		if err := rows.Scan(&v.VehicleID, &v.Latitude, &v.Longitude, &v.Timestamp); err != nil {
			return nil, err
		}
		res = append(res, v)
	}
	return res, nil
}
