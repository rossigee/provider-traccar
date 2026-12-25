package resource

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/pkg/errors"
)

const (
	// ServerResourceType is the type for Traccar server resources.
	ServerResourceType = "traccarserver"
)

// TraccarServer represents a Traccar server resource.
type TraccarServer struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Active bool   `json:"active"`
	Host   string `json:"host"`
	Port   int    `json:"port"`
	APIKey string `json:"apiKey"`
}

// NewTraccarServer creates a new Traccar server resource.
func NewTraccarServer(name, host string, port int, apiKey string) *TraccarServer {
	return &TraccarServer{
		Name:   name,
		Active: true,
		Host:   host,
		Port:   port,
		APIKey: apiKey,
	}
}

// MarshalJSON implements json.Marshaler.
func (s *TraccarServer) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"id":     s.ID,
		"name":   s.Name,
		"active": s.Active,
		"host":   s.Host,
		"port":   s.Port,
		"apiKey": s.APIKey,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (s *TraccarServer) UnmarshalJSON(data []byte) error {
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	s.Name = m["name"].(string)
	s.Active = m["active"].(bool)
	s.Host = m["host"].(string)
	s.Port = int(m["port"].(float64))
	s.APIKey = m["apiKey"].(string)
	s.ID = fmt.Sprintf("server-%s", s.Name)
	return nil
}

// GetServerFromAPI fetches server details from Traccar API.
func (c *TraccarClient) GetServer(ctx context.Context, serverID string) (*TraccarServer, error) {
	url := fmt.Sprintf("%s/server/%s", c.baseURL, serverID)
	resp, err := c.httpGet(ctx, url)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get server from API")
	}
	var server TraccarServer
	if err := json.Unmarshal(resp, &server); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal server response")
	}
	return &server, nil
}

// CreateServerFromAPI creates a new server in Traccar.
func (c *TraccarClient) CreateServer(ctx context.Context, server *TraccarServer) error {
	url := fmt.Sprintf("%s/server", c.baseURL)
	data, err := json.Marshal(server)
	if err != nil {
		return errors.Wrap(err, "failed to marshal server")
	}
	resp, err := c.httpPost(ctx, url, data)
	if err != nil {
		return errors.Wrap(err, "failed to create server")
	}
	if err := json.Unmarshal(resp, server); err != nil {
		return errors.Wrap(err, "failed to unmarshal server response")
	}
	return nil
}

// UpdateServerFromAPI updates a server in Traccar.
func (c *TraccarClient) UpdateServer(ctx context.Context, server *TraccarServer) error {
	url := fmt.Sprintf("%s/server/%s", c.baseURL, server.ID)
	data, err := json.Marshal(server)
	if err != nil {
		return errors.Wrap(err, "failed to marshal server")
	}
	resp, err := c.httpPut(ctx, url, data)
	if err != nil {
		return errors.Wrap(err, "failed to update server")
	}
	if err := json.Unmarshal(resp, server); err != nil {
		return errors.Wrap(err, "failed to unmarshal server response")
	}
	return nil
}

// DeleteServerFromAPI deletes a server from Traccar.
func (c *TraccarClient) DeleteServer(ctx context.Context, serverID string) error {
	url := fmt.Sprintf("%s/server/%s", c.baseURL, serverID)
	resp, err := c.httpDelete(ctx, url)
	if err != nil {
		return errors.Wrap(err, "failed to delete server")
	}
	if err := json.Unmarshal(resp, &struct{}{}); err != nil {
		return errors.Wrap(err, "failed to unmarshal delete response")
	}
	return nil
}

// httpGet performs an HTTP GET request.
func (c *TraccarClient) httpGet(ctx context.Context, url string) ([]byte, error) {
	return nil, nil
}

// httpPost performs an HTTP POST request.
func (c *TraccarClient) httpPost(ctx context.Context, url string, data []byte) ([]byte, error) {
	return nil, nil
}

// httpPut performs an HTTP PUT request.
func (c *TraccarClient) httpPut(ctx context.Context, url string, data []byte) ([]byte, error) {
	return nil, nil
}

// httpDelete performs an HTTP DELETE request.
func (c *TraccarClient) httpDelete(ctx context.Context, url string) ([]byte, error) {
	return nil, nil
}
