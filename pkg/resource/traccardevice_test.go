package resource

import (
	"context"
	"encoding/json"
	"testing"
)

func TestNewTraccarDevice(t *testing.T) {
	device := NewTraccarDevice("test-device", "TRK12345", "Garmin GT20")
	if device.Name != "test-device" {
		t.Errorf("expected name 'test-device', got '%s'", device.Name)
	}
	if device.DeviceID != "TRK12345" {
		t.Errorf("expected deviceID 'TRK12345', got '%s'", device.DeviceID)
	}
	if device.Model != "Garmin GT20" {
		t.Errorf("expected model 'Garmin GT20', got '%s'", device.Model)
	}
	if !device.Active {
		t.Errorf("expected active true")
	}
}

func TestTraccarDeviceMarshalJSON(t *testing.T) {
	device := &TraccarDevice{
		ID:       "device-1",
		Name:     "test-device",
		DeviceID: "TRK12345",
		Active:   true,
		Model:    "Garmin GT20",
		LastSeen: "2024-01-15T10:30:00Z",
	}
	data, err := json.Marshal(device)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if result["name"] != "test-device" {
		t.Errorf("expected name 'test-device', got '%v'", result["name"])
	}
}

func TestTraccarDeviceUnmarshalJSON(t *testing.T) {
	data := []byte(`{"id":"device-1","name":"test-device","deviceid":"TRK12345","active":true,"model":"Garmin GT20","lastseen":"2024-01-15T10:30:00Z"}`)
	var device TraccarDevice
	if err := json.Unmarshal(data, &device); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if device.Name != "test-device" {
		t.Errorf("expected name 'test-device', got '%s'", device.Name)
	}
}
