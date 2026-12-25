package resource

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/pkg/errors"
)

const (
	// UserResourceType is the type for Traccar user resources.
	UserResourceType = "traccaruser"
)

// TraccarUser represents a Traccar user resource.
type TraccarUser struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Username string `json:"username"`
	Active   bool   `json:"active"`
	Role     string `json:"role"`
}

// NewTraccarUser creates a new Traccar user resource.
func NewTraccarUser(name, username, role string) *TraccarUser {
	return &TraccarUser{
		Name:     name,
		Username: username,
		Role:     role,
		Active:   true,
	}
}

// MarshalJSON implements json.Marshaler.
func (u *TraccarUser) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]interface{}{
		"id":     u.ID,
		"name":   u.Name,
		"username": u.Username,
		"active":  u.Active,
		"role":    u.Role,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (u *TraccarUser) UnmarshalJSON(data []byte) error {
	var m map[string]interface{}
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	u.Name = m["name"].(string)
	u.Username = m["username"].(string)
	u.Active = m["active"].(bool)
	u.Role = m["role"].(string)
	u.ID = fmt.Sprintf("user-%s", u.Name)
	return nil
}

// GetUserFromAPI fetches user details from Traccar API.
func (c *TraccarClient) GetUser(ctx context.Context, userID string) (*TraccarUser, error) {
	url := fmt.Sprintf("%s/user/%s", c.baseURL, userID)
	resp, err := c.httpGet(ctx, url)
	if err != nil {
		return nil, errors.Wrap(err, "failed to get user from API")
	}
	var user TraccarUser
	if err := json.Unmarshal(resp, &user); err != nil {
		return nil, errors.Wrap(err, "failed to unmarshal user response")
	}
	return &user, nil
}

// CreateUserFromAPI creates a new user in Traccar.
func (c *TraccarClient) CreateUser(ctx context.Context, user *TraccarUser) error {
	url := fmt.Sprintf("%s/user", c.baseURL)
	data, err := json.Marshal(user)
	if err != nil {
		return errors.Wrap(err, "failed to marshal user")
	}
	resp, err := c.httpPost(ctx, url, data)
	if err != nil {
		return errors.Wrap(err, "failed to create user")
	}
	if err := json.Unmarshal(resp, user); err != nil {
		return errors.Wrap(err, "failed to unmarshal user response")
	}
	return nil
}

// UpdateUserFromAPI updates a user in Traccar.
func (c *TraccarClient) UpdateUser(ctx context.Context, user *TraccarUser) error {
	url := fmt.Sprintf("%s/user/%s", c.baseURL, user.ID)
	data, err := json.Marshal(user)
	if err != nil {
		return errors.Wrap(err, "failed to marshal user")
	}
	resp, err := c.httpPut(ctx, url, data)
	if err != nil {
		return errors.Wrap(err, "failed to update user")
	}
	if err := json.Unmarshal(resp, user); err != nil {
		return errors.Wrap(err, "failed to unmarshal user response")
	}
	return nil
}

// DeleteUserFromAPI deletes a user from Traccar.
func (c *TraccarClient) DeleteUser(ctx context.Context, userID string) error {
	url := fmt.Sprintf("%s/user/%s", c.baseURL, userID)
	resp, err := c.httpDelete(ctx, url)
	if err != nil {
		return errors.Wrap(err, "failed to delete user")
	}
	if err := json.Unmarshal(resp, &struct{}{}); err != nil {
		return errors.Wrap(err, "failed to unmarshal delete response")
	}
	return nil
}
