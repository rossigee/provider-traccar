package resource

import (
	"encoding/json"
	"testing"
)

func TestNewTraccarUser(t *testing.T) {
	user := NewTraccarUser("test-user", "john.doe", "admin")
	if user.Name != "test-user" {
		t.Errorf("expected name 'test-user', got '%s'", user.Name)
	}
	if user.Username != "john.doe" {
		t.Errorf("expected username 'john.doe', got '%s'", user.Username)
	}
	if user.Role != "admin" {
		t.Errorf("expected role 'admin', got '%s'", user.Role)
	}
	if !user.Active {
		t.Errorf("expected active true")
	}
}

func TestTraccarUserMarshalJSON(t *testing.T) {
	user := &TraccarUser{
		ID:       "user-1",
		Name:     "test-user",
		Username: "john.doe",
		Active:   true,
		Role:     "admin",
	}
	data, err := json.Marshal(user)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if result["name"] != "test-user" {
		t.Errorf("expected name 'test-user', got '%v'", result["name"])
	}
}

func TestTraccarUserUnmarshalJSON(t *testing.T) {
	data := []byte(`{"id":"user-1","name":"test-user","username":"john.doe","active":true,"role":"admin"}`)
	var user TraccarUser
	if err := json.Unmarshal(data, &user); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if user.Name != "test-user" {
		t.Errorf("expected name 'test-user', got '%s'", user.Name)
	}
}
