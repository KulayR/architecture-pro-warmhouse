package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"smarthome/models"
)

// SensorInfoService handles communication with the Sensor Info microservice
type SensorInfoService struct {
	BaseURL    string
	HTTPClient *http.Client
}

// SensorInfoResponse represents a sensor object returned by Sensor Info Service
type SensorInfoResponse struct {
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

// NewSensorInfoService creates a new service for interacting with Sensor Info Service
func NewSensorInfoService(baseURL string) *SensorInfoService {
	return &SensorInfoService{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

// GetAllSensors retrieves a list of all sensors from Sensor Info Service
func (s *SensorInfoService) GetAllSensors() ([]SensorInfoResponse, error) {
	url := fmt.Sprintf("%s/sensors", s.BaseURL)

	resp, err := s.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error fetching sensors list: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var sensors []SensorInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&sensors); err != nil {
		return nil, fmt.Errorf("error decoding sensors response: %w", err)
	}

	return sensors, nil
}

// GetSensorByID retrieves information about a specific sensor by ID
func (s *SensorInfoService) GetSensorByID(sensorID int) (*SensorInfoResponse, error) {
	url := fmt.Sprintf("%s/sensors/%d", s.BaseURL, sensorID)

	resp, err := s.HTTPClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error fetching sensor with id %d: %w", sensorID, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("sensor with id %d not found", sensorID)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var sensor SensorInfoResponse
	if err := json.NewDecoder(resp.Body).Decode(&sensor); err != nil {
		return nil, fmt.Errorf("error decoding sensor response: %w", err)
	}

	return &sensor, nil
}
