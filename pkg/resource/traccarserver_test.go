package resource

import (
	"context"
	"encoding/json"
	"testing"
)

func TestNewTraccarServer(t *testing.T) {
	server := NewTraccarServer("test-server", "192.168.1.100", 8080, "test-key")
	if server.Name != "test-server" {
		t.Errorf("expected name 'test-server', got '%s'", server.Name)
	}
	if server.Host != "192.168.1.100" {
		t.Errorf("expected host '192.168.1.100', got '%s'", server.Host)
	}
	if server.Port != 8080 {
		t.Errorf("expected port 8080, got %d", server.Port)
	}
	if !server.Active {
		t.Errorf("expected active true")
	}
}

func TestTraccarServerMarshalJSON(t *testing.T) {
	server := &TraccarServer{
		ID:     "server-1",
		Name:   "test-server",
		Active: true,
		Host:   "192.168.1.100",
		Port:   8080,
		APIKey: "test-key",
	}
	data, err := json.Marshal(server)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if result["name"] != "test-server" {
		t.Errorf("expected name 'test-server', got '%v'", result["name"])
	}
}

func TestTraccarServerUnmarshalJSON(t *testing.T) {
	data := []byte(`{"id":"server-1","name":"test-server","active":true,"host":"192.168.1.100","port":8080,"apiKey":"test-key"}`)
	var server TraccarServer
	if err := json.Unmarshal(data, &server); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if server.Name != "test-server" {
		t.Errorf("expected name 'test-server', got '%s'", server.Name)
	}
	if server.Port != 8080 {
		t.Errorf("expected port 8080, got %d", server.Port)
	}
}
