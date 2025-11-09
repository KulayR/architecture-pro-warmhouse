package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"smarthome/models"
)

// SensorControlService handles communication with the Sensor Control microservice
type SensorControlService struct {
	BaseURL    string
	HTTPClient *http.Client
}

// NewSensorControlService creates a new Sensor Control Service instance
func NewSensorControlService(baseURL string) *SensorControlService {
	return &SensorControlService{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// CreateSensorRequest represents the payload for creating a sensor
type CreateSensorRequest struct {
	Name     string           `json:"name" binding:"required"`
	Type     models.SensorType `json:"type" binding:"required"`
	Location string           `json:"location" binding:"required"`
	Unit     string           `json:"unit"`
	Status   string           `json:"status"`
}

// SensorControlResponse represents a sensor object returned by the control service
type SensorControlResponse struct {
	ID          int               `json:"id"`
	Name        string            `json:"name"`
	Type        models.SensorType `json:"type"`
	Location    string            `json:"location"`
	Unit        string            `json:"unit"`
	Value       float64           `json:"value"`
	Status      string            `json:"status"`
	LastUpdated time.Time         `json:"last_updated"`
	CreatedAt   time.Time         `json:"created_at"`
}

// SensorValueUpdateRequest represents the payload for updating a sensor's value
type SensorValueUpdateRequest struct {
	Value  float64 `json:"value"`
	Status string  `json:"status"`
}

// CreateSensor sends a request to create a new sensor
func (s *SensorControlService) CreateSensor(req *CreateSensorRequest) (*SensorControlResponse, error) {
	url := fmt.Sprintf("%s/sensors", s.BaseURL)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("error marshaling create sensor request: %w", err)
	}

	resp, err := s.HTTPClient.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("error sending create sensor request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected response status: %d", resp.StatusCode)
	}

	var sensorResp SensorControlResponse
	if err := json.NewDecoder(resp.Body).Decode(&sensorResp); err != nil {
		return nil, fmt.Errorf("error decoding create sensor response: %w", err)
	}

	return &sensorResp, nil
}

// UpdateSensorValue updates the value and status of an existing sensor
func (s *SensorControlService) UpdateSensorValue(sensorID int, req *SensorValueUpdateRequest) (*SensorControlResponse, error) {
	url := fmt.Sprintf("%s/sensors/%d/value", s.BaseURL, sensorID)

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("error marshaling sensor value update request: %w", err)
	}

	httpReq, err := http.NewRequest(http.MethodPatch, url, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("error creating PATCH request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.HTTPClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("error sending PATCH request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected response status: %d", resp.StatusCode)
	}

	var updatedSensor SensorControlResponse
	if err := json.NewDecoder(resp.Body).Decode(&updatedSensor); err != nil {
		return nil, fmt.Errorf("error decoding sensor update response: %w", err)
	}

	return &updatedSensor, nil
}
