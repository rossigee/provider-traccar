package resource

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/pkg/errors"
)

const (
	// DeviceResourceType is the type for Traccar device resources.
	DeviceResourceType = "traccardevice"
)

// TraccarDevice represents a Traccar device resource.
type TraccarDevice struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	DeviceID string `json:"deviceid"`
	Active   bool   `json:"active"`
	Model    string `json:"model"`
	Active   bool   `json:"active"`
	LastSeen string `json:"lastseen"`
}

// NewTraccarDevice creates a new Traccar device resource.
func NewTraccarDevice(name, deviceID, model string) *TraccarDevice {
	return &TraccarDevice{
		Name:     name,
		DeviceID: deviceID,
		Model:    model,
		Active:   true,
	}
}

// MarshalJSON implements json.Marshaler.
func (d *TraccarDevice) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"id":       d.ID,
		"name":     d.Name,
		"deviceid": d.DeviceID,
		"active":   d.Active,
		"model":    d.Model,
		"lastseen": d.LastSeen,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (d *TraccarDevice) UnmarshalJSON(data []byte) error {
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	d.Name = m["name"].(string)
	d.DeviceID = m["deviceid"].(string)
	d.Active = m["active"].(bool)
	d.Model = m["model"].(string)
	d.LastSeen = m["lastseen"].(string)
	d.ID = fmt.Sprintf("device-%s", d.Name)
	return nil
}

// GetDeviceFromAPI fetches device details from Traccar API.
func (c *TraccarClient) GetDevice(ctx context.Context, deviceID string) (*TraccarDevice, error) {
	url := fmt.Sprintf("%s/device/%s", c.baseURL, deviceID)
	resp, err := c.httpGet(ctx, url)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get device from API")
	}
	var device TraccarDevice
	if err := json.Unmarshal(resp, &device); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal device response")
	}
	return &device, nil
}

// CreateDeviceFromAPI creates a new device in Traccar.
func (c *TraccarClient) CreateDevice(ctx context.Context, device *TraccarDevice) error {
	url := fmt.Sprintf("%s/device", c.baseURL)
	data, err := json.Marshal(device)
	if err != nil {
		return errors.Wrap(err, "failed to marshal device")
	}
	resp, err := c.httpPost(ctx, url, data)
	if err != nil {
		return errors.Wrap(err, "failed to create device")
	}
	if err := json.Unmarshal(resp, device); err != nil {
		return errors.Wrap(err, "failed to unmarshal device response")
	}
	return nil
}

// UpdateDeviceFromAPI updates a device in Traccar.
func (c *TraccarClient) UpdateDevice(ctx context.Context, device *TraccarDevice) error {
	url := fmt.Sprintf("%s/device/%s", c.baseURL, device.ID)
	data, err := json.Marshal(device)
	if err != nil {
		return errors.Wrap(err, "failed to marshal device")
	}
	resp, err := c.httpPut(ctx, url, data)
	if err != nil {
		return errors.Wrap(err, "failed to update device")
	}
	if err := json.Unmarshal(resp, device); err != nil {
		return errors.Wrap(err, "failed to unmarshal device response")
	}
	return nil
}

// DeleteDeviceFromAPI deletes a device from Traccar.
func (c *TraccarClient) DeleteDevice(ctx context.Context, deviceID string) error {
	url := fmt.Sprintf("%s/device/%s", c.baseURL, deviceID)
	resp, err := c.httpDelete(ctx, url)
	if err != nil {
		return errors.Wrap(err, "failed to delete device")
	}
	if err := json.Unmarshal(resp, &struct{}{}); err != nil {
		return errors.Wrap(err, "failed to unmarshal delete response")
	}
	return nil
}
