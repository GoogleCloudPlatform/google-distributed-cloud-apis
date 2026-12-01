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

	networkingv1 "github.com/googlecloudplatform/google-distributed-cloud-apis/pkg/apis/public/networking/v1"
)

// +gdcloud:manifest:relevant=false,oc=unet
// +genclient
// +genclient:nonNamespaced
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster,shortName=fgreplica
// Represents a global `FlowGenerator` resource that is synced to a particular
// zonal API server.
type FlowGeneratorReplica struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// The desired configuration for the `FlowGenerator` resource in the zone.
	Spec FlowGeneratorSpec `json:"spec,omitempty"`

	// The observed state of the `FlowGenerator` resource in the zone.
	Status networkingv1.FlowGeneratorStatus `json:"status,omitempty"`
}

// +gdcloud:manifest:relevant=false,oc=unet
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// Defines a list of `FlowGeneratorReplica` resources.
type FlowGeneratorReplicaList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	// A list of `FlowGeneratorReplica` resources.
	Items []FlowGeneratorReplica `json:"items"`
}

func init() {
	SchemeBuilder.Register(
		&FlowGeneratorReplica{},
		&FlowGeneratorReplicaList{},
	)
}
