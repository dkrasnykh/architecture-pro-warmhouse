package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"smarthome/models"
	"time"

	"github.com/google/uuid"
)

// DeviceService handles fetching temperature data from external API
type DeviceService struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewDeviceService creates a new temperature service
func NewDeviceService(baseURL string) *DeviceService {
	return &DeviceService{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// Device модель утройства
type Device struct {
	ExternalID   int       `json:"external_id"`
	Type         string    `json:"device_type"`
	HouseID      uuid.UUID `json:"house_id"`
	SerialNumber string    `json:"serial_number"`
	State        string    `json:"state"`
	Value        float64   `json:"value"`
}

func convert(sensor models.Sensor) Device {
	return Device{
		ExternalID:   sensor.ID,
		Type:         "sensor",
		HouseID:      uuid.New(),
		SerialNumber: sensor.Unit,
		State:        sensor.Status,
		Value:        sensor.Value,
	}
}

// SendUpdates ...
func (s *DeviceService) SendUpdates(sensor models.Sensor) error {
	jsonPayload, err := json.Marshal(convert(sensor))
	if err != nil {
		return fmt.Errorf("marshal error: %w", err)
	}
	url := fmt.Sprintf("%s/device", s.BaseURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonPayload))
	if err != nil {
		return fmt.Errorf("request error: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.HTTPClient.Do(req)
	if err != nil {
		return fmt.Errorf("http error: %w", err)
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return fmt.Errorf("bad status: %d", resp.StatusCode)
	}
	return nil
}
