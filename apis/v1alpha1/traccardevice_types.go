/*
Copyright 2025.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// TraccarDeviceSpec defines the desired state of TraccarDevice.
type TraccarDeviceSpec struct {
	// ForProvider sets the desired state of the Traccar device.
	ForProvider TraccarDeviceParameters `json:"forProvider"`
	// Reference to the Traccar server.
	ServerRef CrossplaneReference `json:"serverRef"`
}

// CrossplaneReference is a reference to another Crossplane resource.
type CrossplaneReference struct {
	// Name of the referenced resource.
	Name string `json:"name"`
}

// TraccarDeviceParameters define the desired parameters of a Traccar device.
type TraccarDeviceParameters struct {
	// Name is the name of the Traccar device.
	Name string `json:"name"`
	// DeviceID is the unique device identifier.
	DeviceID string `json:"deviceid"`
	// Model is the model of the device.
	Model string `json:"model"`
	// Active indicates if the device is active.
	Active *bool `json:"active,omitempty"`
}

// TraccarDeviceStatus defines the observed state of TraccarDevice.
type TraccarDeviceStatus struct {
	// ForProvider holds the actual state of the Traccar device.
	ForProvider TraccarDeviceResult `json:"forProvider"`
	// Conditions holds the conditions for the Traccar device.
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// TraccarDeviceResult holds the result of the Traccar device.
type TraccarDeviceResult struct {
	// ID is the unique identifier of the Traccar device.
	ID string `json:"id"`
	// Name is the name of the Traccar device.
	Name string `json:"name"`
	// Active indicates if the device is active.
	Active bool `json:"active"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="NAME",type=string,JSONPath=`.spec.forProvider.name`
// +kubebuilder:printcolumn:name="DEVICE_ID",type=string,JSONPath=`.spec.forProvider.deviceid`
// +kubebuilder:printcolumn:name="ACTIVE",type=boolean,JSONPath=`.spec.forProvider.active`
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=`.metadata.creationTimestamp`

// TraccarDevice is the Schema for the traccardvices API.
type TraccarDevice struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TraccarDeviceSpec   `json:"spec,omitempty"`
	Status TraccarDeviceStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// TraccarDeviceList contains a list of TraccarDevice.
type TraccarDeviceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TraccarDevice `json:"items"`
}

func init() {
	SchemeBuilder.Register(&TraccarDevice{}, &TraccarDeviceList{})
}
