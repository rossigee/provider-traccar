package resource

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/pkg/errors"
)

const (
	// TraccarAPIURL is the base URL for the Traccar API.
	TraccarAPIURL = "https://traccar.example.com/api"
)

// TraccarClient is the client for interacting with Traccar API.
type TraccarClient struct {
	baseURL string
	client  *http.Client
}

// NewTraccarClient creates a new TraccarClient.
func NewTraccarClient(baseURL string) *TraccarClient {
	return &TraccarClient{
		baseURL: baseURL,
		client:  &http.Client{},
	}
}

// HTTP methods
func (c *TraccarClient) httpGet(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create GET request")
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, errors.Wrap(err, "failed to execute GET request")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read response body")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	return body, nil
}

func (c *TraccarClient) httpPost(ctx context.Context, url string, data []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, nil)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create POST request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.getAPIKey())
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, errors.Wrap(err, "failed to execute POST request")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read response body")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	return body, nil
}

func (c *TraccarClient) httpPut(ctx context.Context, url string, data []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, nil)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create PUT request")
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.getAPIKey())
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, errors.Wrap(err, "failed to execute PUT request")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read response body")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status: %d", resp.StatusCode)
	}
	return body, nil
}

func (c *TraccarClient) httpDelete(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return nil, errors.Wrap(err, "failed to create DELETE request")
	}
	req.Header.Set("Authorization", "Bearer "+c.getAPIKey())
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, errors.Wrap(err, "failed to execute DELETE request")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, errors.Wrap(err, "failed to read response body")
	}
	return body, nil
}

func (c *TraccarClient) getAPIKey() string {
	// Implementation to get API key from context or configuration
	return ""
}

// ListDevices lists all devices for a server.
func (c *TraccarClient) ListDevices(ctx context.Context, serverID string) ([]TraccarDevice, error) {
	url := fmt.Sprintf("%s/server/%s/device", c.baseURL, serverID)
	resp, err := c.httpGet(ctx, url)
	if err != nil {
		return nil, errors.Wrap(err, "failed to list devices")
	}
	var devices []TraccarDevice
	if err := json.Unmarshal(resp, &devices); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal devices")
	}
	return devices, nil
}

// ListUsers lists all users for a server.
func (c *TraccarClient) ListUsers(ctx context.Context, serverID string) ([]TraccarUser, error) {
	url := fmt.Sprintf("%s/server/%s/user", c.baseURL, serverID)
	resp, err := c.httpGet(ctx, url)
	if err != nil {
		return nil, errors.Wrap(err, "failed to list users")
	}
	var users []TraccarUser
	if err := json.Unmarshal(resp, &users); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal users")
	}
	return users, nil
}
