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

// TraccarUserSpec defines the desired state of TraccarUser.
type TraccarUserSpec struct {
	// ForProvider sets the desired state of the Traccar user.
	ForProvider TraccarUserParameters `json:"forProvider"`
	// Reference to the Traccar server.
	ServerRef CrossplaneReference `json:"serverRef"`
}

// TraccarUserParameters define the desired parameters of a Traccar user.
type TraccarUserParameters struct {
	// Name is the name of the Traccar user.
	Name string `json:"name"`
	// Username is the username for the user.
	Username string `json:"username"`
	// Role is the role of the user.
	Role string `json:"role"`
	// Active indicates if the user is active.
	Active *bool `json:"active,omitempty"`
}

// TraccarUserStatus defines the observed state of TraccarUser.
type TraccarUserStatus struct {
	// ForProvider holds the actual state of the Traccar user.
	ForProvider TraccarUserResult `json:"forProvider"`
	// Conditions holds the conditions for the Traccar user.
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// TraccarUserResult holds the result of the Traccar user.
type TraccarUserResult struct {
	// ID is the unique identifier of the Traccar user.
	ID string `json:"id"`
	// Name is the name of the Traccar user.
	Name string `json:"name"`
	// Active indicates if the user is active.
	Active bool `json:"active"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="NAME",type=string,JSONPath=`.spec.forProvider.name`
// +kubebuilder:printcolumn:name="USERNAME",type=string,JSONPath=`.spec.forProvider.username`
// +kubebuilder:printcolumn:name="ACTIVE",type=boolean,JSONPath=`.spec.forProvider.active`
// +kubebuilder:printcolumn:name="AGE",type=date,JSONPath=`.metadata.creationTimestamp`

// TraccarUser is the Schema for the traccarusers API.
type TraccarUser struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   TraccarUserSpec   `json:"spec,omitempty"`
	Status TraccarUserStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// TraccarUserList contains a list of TraccarUser.
type TraccarUserList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []TraccarUser `json:"items"`
}

func init() {
	SchemeBuilder.Register(&TraccarUser{}, &TraccarUserList{})
}
