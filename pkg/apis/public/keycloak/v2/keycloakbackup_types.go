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

package v2

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// KeycloakBackupSpec defines an on-demand backup snapshot request.
type KeycloakBackupSpec struct {
	// KeycloakRef references the target ManagedKeycloak instance in the same namespace.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="keycloakRef is immutable after creation"
	KeycloakRef corev1.LocalObjectReference `json:"keycloakRef"`
}

// BackupPhase represents the lifecycle phase of an on-demand snapshot.
// +kubebuilder:validation:Enum=Pending;InProgress;Succeeded;Failed
type BackupPhase string

// KeycloakBackupStatus surfaces snapshot progress and artifact verification.
type KeycloakBackupStatus struct {
	// Phase surfaces snapshot progress (Pending, InProgress, Succeeded, Failed).
	// +kubebuilder:validation:Enum=Pending;InProgress;Succeeded;Failed
	// +optional
	Phase BackupPhase `json:"phase,omitempty"`

	// CreateTime is the timestamp when the manual backup request was created.
	// +optional
	CreateTime *metav1.Time `json:"createTime,omitempty"`

	// CompleteTime is the timestamp when the manual backup snapshot was completed.
	// +optional
	CompleteTime *metav1.Time `json:"completeTime,omitempty"`

	// Conditions provides standard lifecycle condition history.
	// +optional
	// +patchStrategy=merge
	// +patchMergeKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type"`
}

// +genclient
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +gdcloud:manifest:relevant=false,oc=keycloak
// +kubebuilder:printcolumn:name="Keycloak",type=string,JSONPath=`.spec.keycloakRef.name`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="CompleteTime",type=date,JSONPath=`.status.completeTime`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// KeycloakBackup represents an on-demand / ad-hoc manual snapshot before high-risk operations (maintenance, major upgrades).
type KeycloakBackup struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// The desired state of the KeycloakBackup.
	Spec KeycloakBackupSpec `json:"spec,omitempty"`
	// The most recently observed status of the KeycloakBackup.
	Status KeycloakBackupStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// KeycloakBackupList contains a list of KeycloakBackup resources.
type KeycloakBackupList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KeycloakBackup `json:"items"`
}

func init() {
	SchemeBuilder.Register(
		&KeycloakBackup{},
		&KeycloakBackupList{},
	)
}
