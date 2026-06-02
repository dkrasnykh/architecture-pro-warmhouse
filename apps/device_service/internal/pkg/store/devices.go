package store

import (
	"context"
	"fmt"
	"time"

	"github.com/dkrasnykh/architecture-pro-warmhouse/apps/device_service/internal/pkg/domain"
	"github.com/google/uuid"
)

// GetDevices retrieves all devices from db
func (db *DB) GetDevices(ctx context.Context) ([]domain.Device, error) {
	query := `
		SELECT id, device_type, house_id, serial_number, state, value
		FROM devices
		ORDER BY created_at, id
	`

	rows, err := db.Pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("error querying sensors: %w", err)
	}
	defer rows.Close()

	var devices []domain.Device
	for rows.Next() {
		var s domain.Device
		err := rows.Scan(
			&s.ID,
			&s.Type,
			&s.HouseID,
			&s.SerialNumber,
			&s.State,
			&s.Value,
		)
		if err != nil {
			return nil, fmt.Errorf("db.GetDevices: error scanning row: %w", err)
		}
		devices = append(devices, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("db.GetDevices: error iterating rows: %w", err)
	}
	return devices, nil
}

func (db *DB) UpsertDevice(ctx context.Context, d domain.Device) (domain.Device, error) {
	if d.ExternalID == nil {
		return db.CreateDevice(ctx, d)
	}
	saved, err := db.GetDeviceByExternalID(ctx, *d.ExternalID)
	if err == nil {
		d.ID = saved.ID
		return db.updateDevice(ctx, d)
	}
	return db.CreateDevice(ctx, d)
}

// CreateDevice creates a new device in db
func (db *DB) CreateDevice(ctx context.Context, d domain.Device) (domain.Device, error) {
	query := `
		INSERT INTO devices (device_type, house_id, serial_number, state, value, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, device_type, house_id, serial_number, state, value
	`

	now := time.Now()
	var sensor domain.Device
	err := db.Pool.QueryRow(ctx, query,
		d.Type,
		d.HouseID,
		d.SerialNumber,
		d.State,
		d.Value,
		now,
		now,
	).Scan(
		&sensor.ID,
		&sensor.Type,
		&sensor.HouseID,
		&sensor.SerialNumber,
		&sensor.State,
		&sensor.Value,
	)
	if err != nil {
		return domain.Device{}, fmt.Errorf("db.CreateDevice error: %w", err)
	}
	return sensor, nil
}

// updateDevice updates an existing sensor
func (db *DB) updateDevice(ctx context.Context, s domain.Device) (domain.Device, error) {
	// Build the update query dynamically based on which fields are provided
	query := "UPDATE devices SET updated_at = $1"
	args := []interface{}{time.Now()}
	argCount := 2

	if s.Type != "" {
		query += fmt.Sprintf(", device_type = $%d", argCount)
		args = append(args, s.Type)
		argCount++
	}

	if s.HouseID != uuid.Nil {
		query += fmt.Sprintf(", house_id = $%d", argCount)
		args = append(args, s.HouseID)
		argCount++
	}

	if s.SerialNumber != "" {
		query += fmt.Sprintf(", serial_number = $%d", argCount)
		args = append(args, s.SerialNumber)
		argCount++
	}

	if s.State != "" {
		query += fmt.Sprintf(", state = $%d", argCount)
		args = append(args, s.State)
		argCount++
	}

	if s.Value != 0 {
		query += fmt.Sprintf(", value = $%d", argCount)
		args = append(args, s.Value)
		argCount++
	}

	// Add the WHERE clause and RETURNING clause
	query += ` WHERE id = $` + fmt.Sprintf("%d", argCount) + `
		RETURNING id, external_id, device_type, house_id, serial_number, state, value`

	args = append(args, s.ID)

	var device domain.Device
	err := db.Pool.QueryRow(ctx, query, args...).Scan(
		&device.ID,
		&device.ExternalID,
		&device.Type,
		&device.HouseID,
		&device.SerialNumber,
		&device.State,
		&device.Value,
	)
	if err != nil {
		return domain.Device{}, fmt.Errorf("db.updateDevice error: %w", err)
	}
	return device, nil
}

// GetDeviceByExternalID retrieves a device by external id
func (db *DB) GetDeviceByExternalID(ctx context.Context, id int) (domain.Device, error) {
	query := `
		SELECT id, external_id, device_type, house_id, serial_number, state, value
		FROM devices
		WHERE external_id = $1
	`

	var s domain.Device
	err := db.Pool.QueryRow(ctx, query, id).Scan(
		&s.ID,
		&s.ExternalID,
		&s.Type,
		&s.HouseID,
		&s.SerialNumber,
		&s.State,
		&s.Value,
	)
	if err != nil {
		return domain.Device{}, fmt.Errorf("db.GetDeviceByExternalID error: %w", err)
	}

	return s, nil
}
