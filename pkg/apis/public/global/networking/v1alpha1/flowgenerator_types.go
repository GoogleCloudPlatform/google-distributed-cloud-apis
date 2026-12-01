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

	globalv1alpha1 "github.com/googlecloudplatform/google-distributed-cloud-apis/pkg/apis/common/global/v1alpha1"
	networkingv1 "github.com/googlecloudplatform/google-distributed-cloud-apis/pkg/apis/public/networking/v1"
)

// The name is also the name of the zonal FlowGenerator in each zone it runs in,
// and so the value of the networking.private.gdc.goog/flowgenerator label on
// its FlowTraces, which must fit a label value.
// +kubebuilder:validation:XValidation:rule="size(self.metadata.name) <= 63",message="FlowGenerator name must be no more than 63 characters"

// +gdcloud:manifest:relevant=false,oc=unet
// +genclient
// +genclient:nonNamespaced
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster,shortName=fg
// Defines the schema for the global `FlowGenerator` API.
type FlowGenerator struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// The desired configuration for the global `FlowGenerator` resource.
	Spec FlowGeneratorSpec `json:"spec,omitempty"`

	// The observed state of the global `FlowGenerator` resource.
	Status FlowGeneratorStatus `json:"status,omitempty"`
}

// +gdcloud:manifest:relevant=false,oc=unet
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// Defines a list of global `FlowGenerator` resources.
type FlowGeneratorList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	// A list of global `FlowGenerator` resources.
	Items []FlowGenerator `json:"items"`
}

// There is deliberately no top-level TraceID. A global FlowGenerator can fan out
// to several zones, and each propagated replica is given its own block of IDs,
// so a single value could not represent them. Each zone reports its traces, with
// the TraceID, source port and state of each, in Zones[].ReplicaStatus.Traces.

// Defines the observed state of a global `FlowGenerator` resource. Each zone
// reports its traces, with the trace ID, source port and state of each, in
// `zones[].replicaStatus.traces`.
type FlowGeneratorStatus struct {
	globalv1alpha1.MuxStatus `json:",inline"`

	// The status of the resource in each zone where it is rolled out.
	// +listType=map
	// +listMapKey=name
	Zones []FlowGeneratorZoneStatus `json:"zones,omitempty"`
}

// Provides the status of a `FlowGenerator` resource rolling out to a particular
// zone.
type FlowGeneratorZoneStatus struct {
	globalv1alpha1.ZoneStatus `json:",inline"`

	// The reconciliation status of the replica, collected from the zonal API
	// server. Any condition with an `observedGeneration` less than
	// `rolloutStatus.replicaGeneration` is out of date.
	ReplicaStatus networkingv1.FlowGeneratorStatus `json:"replicaStatus,omitempty"`
}

func init() {
	SchemeBuilder.Register(
		&FlowGenerator{},
		&FlowGeneratorList{},
	)
}
