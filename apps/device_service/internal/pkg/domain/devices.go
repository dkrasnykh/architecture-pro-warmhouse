package domain

import (
	"github.com/google/uuid"
)

// DeviceType тип устройства
type DeviceType string

const (
	// DeviceTypeSensor датчик
	DeviceTypeSensor = "sensor"
	// DeviceTypeRelay реле
	DeviceTypeRelay = "relay"
)

// Device модель утройства
type Device struct {
	ID           uuid.UUID  `db:"id" json:"id"`
	ExternalID   *int       `db:"external_id" json:"external_id,omitempty"`
	Type         DeviceType `db:"device_type" json:"device_type"`
	HouseID      uuid.UUID  `db:"house_id" json:"house_id"`
	SerialNumber string     `db:"serial_number" json:"serial_number"`
	State        string     `db:"state" json:"state"`
	Value        float64    `db:"value" json:"value"`
}
