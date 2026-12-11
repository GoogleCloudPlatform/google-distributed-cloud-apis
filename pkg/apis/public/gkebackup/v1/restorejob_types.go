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

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Defines the desired state of a restoration.
type RestoreJobSpec struct {
	// RestoreName is the control plane Restore name that the RestoreJob is
	// executing against. The name is immutable.
	// +kubebuilder:validation:Required
	RestoreName string `json:"restoreName"`
}

// The current phase of a restore job.
// +kubebuilder:validation:Enum=New;InProgress;Succeeded;Failed
type RestoreJobPhase string

// The supported phases of the restore.
const (
	RestoreJobPhaseNew        RestoreJobPhase = "New"
	RestoreJobPhaseInProgress RestoreJobPhase = "InProgress"
	RestoreJobPhaseSucceeded  RestoreJobPhase = "Succeeded"
	RestoreJobPhaseFailed     RestoreJobPhase = "Failed"
)

// Defines the observed state of a restore job.
type RestoreJobStatus struct {
	// The current status of a restore.
	// +optional
	Phase *RestoreJobPhase `json:"phase,omitempty"`

	// A human-readable message indicating details about why the backup
	// restoration is in this state.
	// +optional
	Message *string `json:"message,omitempty"`

	// A camel case string that describes any update and is used
	// for machine parsing and tidy display.
	// +optional
	Reason *string `json:"reason,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.phase"
// +kubebuilder:storageversion
// +gdcloud:manifest:relevant=false,oc=back

// Defines the schema for the `RestoreJob` API
type RestoreJob struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   RestoreJobSpec   `json:"spec,omitempty"`
	Status RestoreJobStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// Contains a list of `RestoreJob` resources.
type RestoreJobList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []RestoreJob `json:"items"`
}

func init() {
	SchemeBuilder.Register(&RestoreJob{}, &RestoreJobList{})
}
