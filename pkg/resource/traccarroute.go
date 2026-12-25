package resource

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/pkg/errors"
)

const (
	// RouteResourceType is the type for Traccar route resources.
	RouteResourceType = "traccarroute"
)

// TraccarRoute represents a Traccar route resource.
type TraccarRoute struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Active   bool   `json:"active"`
	Devices  []int  `json:"devices"`
	Color    string `json:"color"`
}

// NewTraccarRoute creates a new Traccar route resource.
func NewTraccarRoute(name string, devices []int) *TraccarRoute {
	return &TraccarRoute{
		Name:     name,
		Active:   true,
		Devices:  devices,
		Color:    "#00ff00",
	}
}

// MarshalJSON implements json.Marshaler.
func (r *TraccarRoute) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"id":     r.ID,
		"name":   r.Name,
		"active":  r.Active,
		"devices": r.Devices,
		"color":   r.Color,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (r *TraccarRoute) UnmarshalJSON(data []byte) error {
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	r.Name = m["name"].(string)
	r.Active = m["active"].(bool)
	r.Devices = []int(m["devices"].([]interface{}))
	r.Color = m["color"].(string)
	r.ID = fmt.Sprintf("route-%s", r.Name)
	return nil
}

// GetRouteFromAPI fetches route details from Traccar API.
func (c *TraccarClient) GetRoute(ctx context.Context, routeID string) (*TraccarRoute, error) {
	url := fmt.Sprintf("%s/route/%s", c.baseURL, routeID)
	resp, err := c.httpGet(ctx, url)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get route from API")
	}
	var route TraccarRoute
	if err := json.Unmarshal(resp, &route); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal route response")
	}
	return &route, nil
}

// CreateRouteFromAPI creates a new route in Traccar.
func (c *TraccarClient) CreateRoute(ctx context.Context, route *TraccarRoute) error {
	url := fmt.Sprintf("%s/route", c.baseURL)
	data, err := json.Marshal(route)
	if err != nil {
		return errors.Wrap(err, "failed to marshal route")
	}
	resp, err := c.httpPost(ctx, url, data)
	if err != nil {
		return errors.Wrap(err, "failed to create route")
	}
	if err := json.Unmarshal(resp, route); err != nil {
		return errors.Wrap(err, "failed to unmarshal route response")
	}
	return nil
}

// UpdateRouteFromAPI updates a route in Traccar.
func (c *TraccarClient) UpdateRoute(ctx context.Context, route *TraccarRoute) error {
	url := fmt.Sprintf("%s/route/%s", c.baseURL, route.ID)
	data, err := json.Marshal(route)
	if err != nil {
		return errors.Wrap(err, "failed to marshal route")
	}
	resp, err := c.httpPut(ctx, url, data)
	if err != nil {
		return errors.Wrap(err, "failed to update route")
	}
	if err := json.Unmarshal(resp, route); err != nil {
		return errors.Wrap(err, "failed to unmarshal route response")
	}
	return nil
}

// DeleteRouteFromAPI deletes a route from Traccar.
func (c *TraccarClient) DeleteRoute(ctx context.Context, routeID string) error {
	url := fmt.Sprintf("%s/route/%s", c.baseURL, routeID)
	resp, err := c.httpDelete(ctx, url)
	if err != nil {
		return errors.Wrap(err, "failed to delete route")
	}
	if err := json.Unmarshal(resp, &struct{}{}); err != nil {
		return errors.Wrap(err, "failed to unmarshal delete response")
	}
	return nil
}
