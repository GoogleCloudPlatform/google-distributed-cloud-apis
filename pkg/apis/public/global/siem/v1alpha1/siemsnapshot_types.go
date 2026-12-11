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
)

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +gdcloud:manifest:relevant=false,oc=siem

// Represents a snapshot policy of an organization SIEM service.
// +genclient
type SIEMSnapshot struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SIEMSnapshotSpec   `json:"spec"`
	Status SIEMSnapshotStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// Represents a collection of SIEMSnapshot resources.
type SIEMSnapshotList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SIEMSnapshot `json:"items"`
}

// Represents the overall status of a SIEMSnapshot resource.
type SIEMSnapshotStatus struct {
	// Standard status field of a global resource. Used by the mux controller.
	globalv1alpha1.MuxStatus `json:",inline"`

	// Standard status field of a global resource. Used by the mux controller.
	// The list of zone statuses where the resource is rolled out to.
	// +listType=map
	// +listMapKey=name
	Zones []SIEMSnapshotZoneStatus `json:"zones,omitempty"`
}

// Represents the zone-specific status of a SIEMSnapshot resource.
type SIEMSnapshotZoneStatus struct {
	// Standard status field of a global resource. Used by the mux controller.
	globalv1alpha1.ZoneStatus `json:",inline"`

	// Standard status field: the reconciliation status of the replica collected
	// from the zone automatically by the mux controller.
	ReplicaStatus SIEMSnapshotReplicaStatus `json:"replicaStatus,omitempty"`
}

func init() {
	SchemeBuilder.Register(&SIEMSnapshot{}, &SIEMSnapshotList{})
}
