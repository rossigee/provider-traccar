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

// TraccarServerSpec defines the desired state of TraccarServer.
type TraccarServerSpec struct {
	// ForProvider sets the desired state of the Traccar server.
	ForProvider TraccarServerParameters `json:"forProvider"`
}

// TraccarServerParameters define the desired parameters of a Traccar server.
type TraccarServerParameters struct {
	// Name is the name of the Traccar server.
	Name string `json:"name"`
	// Host is the hostname or IP address of the Traccar server.
	Host string `json:"host"`
	// Port is the port number of the Traccar server.
	Port int32 `json:"port"`
	// APIKey is the API key for authentication.
	APIKey string `json:"apiKey"`
	// Active indicates if the server is active.
	Active *bool `json:"active,omitempty"`
}

// TraccarServerStatus defines the observed state of TraccarServer.
type TraccarServerStatus struct {
	// ForProvider holds the actual state of the Traccar server.
	ForProvider TraccarServerResult `json:"forProvider"`
	// Conditions holds the conditions for the Traccar server.
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// TraccarServerResult holds the result of the Traccar server.
type TraccarServerResult struct {
	// ID is the unique identifier of the Traccar server.
	ID string `json:"id"`
	// Name is the name of the Traccar server.
	Name string `json:"name"`
	// Active indicates if the server is active.
	Active bool `json:"active"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="NAME",type=string,JSONPath=`.spec.forProvider.name`
// +kubebuilder:printcolumn:name="HOST",type=string,JSONPath=`.spec.forProvider.host`
// +kubebuilder:printcolumn:name="ACTIVE",type=boolean,JSONPath=`.spec.forProvider.active`
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=`.metadata.creationTimestamp`

// TraccarServer is the Schema for the traccarservers API.
type TraccarServer struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TraccarServerSpec   `json:"spec,omitempty"`
	Status TraccarServerStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// TraccarServerList contains a list of TraccarServer.
type TraccarServerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TraccarServer `json:"items"`
}

func init() {
	SchemeBuilder.Register(&TraccarServer{}, &TraccarServerList{})
}
