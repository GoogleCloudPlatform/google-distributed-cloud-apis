// Copyright 2026 Google LLC
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     https://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +gdcloud:manifest:relevant=false,oc=obj

// Defines the quota metrics, quotas and api rules for the OBJ service. Note: this is based off the QUOTA OC's CRD.
type ObjectQuotaDefinition struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ObjectQuotaDefinitionSpec   `json:"spec"`
	Status ObjectQuotaDefinitionStatus `json:"status,omitempty"`
}

type ObjectQuotaDefinitionSpec struct {
	// The quota metrics that the quotas are defined against.
	Metrics []Metric `json:"metrics,omitempty"`

	// The quotas defined for the service.
	Quotas []Quota `json:"quotas,omitempty"`

	// Whether to enable rate quota in advisory mode for the service. If enabled,
	// then no rate limit enforcement will happen even if configured rate limits
	// are exceeded. Telemetry will still be updated to show exceeded limits.
	// +optional
	EnableAdvisoryMode bool `json:"enableAdvisoryMode"`
}

type ObjectQuotaDefinitionStatus struct {
	// Conditions represents the latest available observations of the ObjectQuotaDefinition's state.
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// Represents a list of ObjectQuotaDefinition
type ObjectQuotaDefinitionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ObjectQuotaDefinition `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ObjectQuotaDefinition{}, &ObjectQuotaDefinitionList{})
}
