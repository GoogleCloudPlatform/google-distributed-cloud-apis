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

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +gdcloud:manifest:relevant=false,oc=siem

// Represents an organization scoped SIEM snapshot replica.
// +genclient
type SIEMSnapshotReplica struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// The desired spec of the SIEMSnapshotReplica.
	Spec SIEMSnapshotSpec `json:"spec,omitempty"`
	// The most recently observed status of the SIEMSnapshotReplica.
	Status SIEMSnapshotReplicaStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

type SIEMSnapshotReplicaList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SIEMSnapshotReplica `json:"items,omitempty"`
}

type SIEMSnapshotSpec struct {
	// PrimaryZone is the primary zone.
	// +kubebuilder:validation:Required
	PrimaryZone string `json:"primaryZone"`
	// Interval is the snapshot frequency.
	// +optional
	// +kubebuilder:validation:XValidation:rule="duration(self) >= duration('1m')",message="interval must be at least 1m"
	Interval *metav1.Duration `json:"interval,omitempty"`
	// RetentionPeriodInDays is the snapshot retention period in days.
	// +optional
	// +kubebuilder:validation:Minimum=1
	RetentionPeriodInDays *int64 `json:"retentionPeriodInDays,omitempty"`
}

type SIEMSnapshotReplicaStatus struct {
	// The observations of this project's overall state.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions       []metav1.Condition `json:"conditions,omitempty"`
	NextSnapshotTime *metav1.Time       `json:"nextSnapshotTime,omitempty"`
	LastSnapshotTime *metav1.Time       `json:"lastSnapshotTime,omitempty"`
	// LastSnapshotName is the name of the most recently triggered snapshot in the primary zone.
	// +optional
	LastSnapshotName string `json:"lastSnapshotName,omitempty"`
	// LastSnapshotState is the last observed Elasticsearch state of LastSnapshotName.
	// +optional
	LastSnapshotState string `json:"lastSnapshotState,omitempty"`
}

func init() {
	SchemeBuilder.Register(&SIEMSnapshotReplica{}, &SIEMSnapshotReplicaList{})
}
