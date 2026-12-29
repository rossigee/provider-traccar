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

// TraccarRouteSpec defines the desired state of TraccarRoute.
type TraccarRouteSpec struct {
	// ForProvider sets the desired state of the Traccar route.
	ForProvider TraccarRouteParameters `json:"forProvider"`
	// Reference to the Traccar server.
	ServerRef CrossplaneReference `json:"serverRef"`
}

// TraccarRouteParameters define the desired parameters of a Traccar route.
type TraccarRouteParameters struct {
	// Name is the name of the Traccar route.
	Name string `json:"name"`
	// Devices is a list of device IDs in the route.
	Devices []int64 `json:"devices"`
	// Color is the color of the route.
	Color string `json:"color"`
	// Active indicates if the route is active.
	Active *bool `json:"active,omitempty"`
}

// TraccarRouteStatus defines the observed state of TraccarRoute.
type TraccarRouteStatus struct {
	// ForProvider holds the actual state of the Traccar route.
	ForProvider TraccarRouteResult `json:"forProvider"`
	// Conditions holds the conditions for the Traccar route.
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// TraccarRouteResult holds the result of the Traccar route.
type TraccarRouteResult struct {
	// ID is the unique identifier of the Traccar route.
	ID string `json:"id"`
	// Name is the name of the Traccar route.
	Name string `json:"name"`
	// Active indicates if the route is active.
	Active bool `json:"active"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="NAME",type=string,JSONPath=`.spec.forProvider.name`
// +kubebuilder:printcolumn:name="COLOR",type=string,JSONPath=`.spec.forProvider.color`
// +kubebuilder:printcolumn:name="ACTIVE",type=boolean,JSONPath=`.spec.forProvider.active`
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=`.metadata.creationTimestamp`

// TraccarRoute is the Schema for the traccarroutes API.
type TraccarRoute struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TraccarRouteSpec   `json:"spec,omitempty"`
	Status TraccarRouteStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// TraccarRouteList contains a list of TraccarRoute.
type TraccarRouteList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TraccarRoute `json:"items"`
}

func init() {
	SchemeBuilder.Register(&TraccarRoute{}, &TraccarRouteList{})
}
