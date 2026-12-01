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

// Contains the namespace and the name of the resource.
type NamespacedName struct {
	// Namespace string. Required.
	Namespace string `json:"namespace"`
	// Name string. Required.
	Name string `json:"name"`
}

// Defines the desired state of the backup job.
type BackupJobSpec struct {
	// The control plane backup name that the backup job is executing against.
	// The name is immutable.
	// +kubebuilder:validation:Required
	BackupName string `json:"backupName"`
}

// The current phase of the backup.
// +kubebuilder:validation:Enum=New;InProgress;Succeeded;Failed
type BackupJobPhase string

// Supported phases of the backup job.
const (
	BackupJobPhaseNew        BackupJobPhase = "New"
	BackupJobPhaseInProgress BackupJobPhase = "InProgress"
	BackupJobPhaseSucceeded  BackupJobPhase = "Succeeded"
	BackupJobPhaseFailed     BackupJobPhase = "Failed"
)

// Defines the observed state of the backup job.
type BackupJobStatus struct {
	// The current phase of the backup.
	// +optional
	Phase *BackupJobPhase `json:"phase"`

	// A human-readable message indicating details about why the backup is in this state.
	// +optional
	Message *string `json:"message,omitempty"`

	// A brief camel case string that describes any update and is used
	// for machine parsing and tidy display.
	// +optional
	Reason *string `json:"reason,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.phase"
// +kubebuilder:storageversion
// +gdcloud:manifest:relevant=false,oc=back

// Defines the schema for the `BackupJob` API.
type BackupJob struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   BackupJobSpec   `json:"spec,omitempty"`
	Status BackupJobStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// Contains a list of backup jobs.
type BackupJobList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []BackupJob `json:"items"`
}

func init() {
	SchemeBuilder.Register(&BackupJob{}, &BackupJobList{})
}
