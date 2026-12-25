package controller

import (
	"testing"

	"github.com/crossplane/crossplane-runtime/pkg/resource"
	"github.com/google/go-cmp/cmp"
)

func TestConnector_Connect(t *testing.T) {
	connector := &connector{kube: &resource.MockClient{}}
	external, err := connector.Connect(nil, nil)
	if err != nil {
		t.Errorf("Connect() error = %v", err)
	}
	if external == nil {
		t.Error("Connect() returned nil external client")
	}
}

func TestExternal_Observe(t *testing.T) {
	external := &external{client: &resource.MockClient{}}
	observation, err := external.Observe(nil, nil)
	if err != nil {
		t.Errorf("Observe() error = %v", err)
	}
	if observation != (resource.ExternalObservation{}) {
		t.Errorf("Observe() returned unexpected observation: %v", observation)
	}
}

func TestExternal_Connect(t *testing.T) {
	external := &external{client: &resource.MockClient{}}
	client, err := external.Connect(nil, nil)
	if err != nil {
		t.Errorf("Connect() error = %v", err)
	}
	if client == nil {
		t.Error("Connect() returned nil client")
	}
}

func TestExternal_Disconnect(t *testing.T) {
	external := &external{client: &resource.MockClient{}}
	err := external.Disconnect(nil, nil)
	if err != nil {
		t.Errorf("Disconnect() error = %v", err)
	}
}

func TestExternal_Create(t *testing.T) {
	external := &external{client: &resource.MockClient{}}
	creation, err := external.Create(nil, nil)
	if err != nil {
		t.Errorf("Create() error = %v", err)
	}
	if creation != (resource.ExternalCreation{}) {
		t.Errorf("Create() returned unexpected creation: %v", creation)
	}
}

func TestExternal_Update(t *testing.T) {
	external := &external{client: &resource.MockClient{}}
	update, err := external.Update(nil, nil)
	if err != nil {
		t.Errorf("Update() error = %v", err)
	}
	if update != (resource.ExternalUpdate{}) {
		t.Errorf("Update() returned unexpected update: %v", update)
	}
}

func TestExternal_Delete(t *testing.T) {
	external := &external{client: &resource.MockClient{}}
	err := external.Delete(nil, nil)
	if err != nil {
		t.Errorf("Delete() error = %v", err)
	}
}
