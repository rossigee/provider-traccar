package resource

import (
	"encoding/json"
	"testing"
)

func TestNewTraccarRoute(t *testing.T) {
	route := NewTraccarRoute("main-route", []int{1, 2, 3})
	if route.Name != "main-route" {
		t.Errorf("expected name 'main-route', got '%s'", route.Name)
	}
	if len(route.Devices) != 3 {
		t.Errorf("expected 3 devices, got %d", len(route.Devices))
	}
	if !route.Active {
		t.Errorf("expected active true")
	}
}

func TestTraccarRouteMarshalJSON(t *testing.T) {
	route := &TraccarRoute{
		ID:     "route-1",
		Name:   "main-route",
		Active: true,
		Devices: []int{1, 2, 3},
		Color:  "#00ff00",
	}
	data, err := json.Marshal(route)
	if err != nil {
		t.Fatalf("failed to marshal: %v", err)
	}
	var result map[string]interface{}
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if result["name"] != "main-route" {
		t.Errorf("expected name 'main-route', got '%v'", result["name"])
	}
}

func TestTraccarRouteUnmarshalJSON(t *testing.T) {
	data := []byte(`{"id":"route-1","name":"main-route","active":true,"devices":[1,2,3],"color":"#00ff00"}`)
	var route TraccarRoute
	if err := json.Unmarshal(data, &route); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}
	if route.Name != "main-route" {
		t.Errorf("expected name 'main-route', got '%s'", route.Name)
	}
}
