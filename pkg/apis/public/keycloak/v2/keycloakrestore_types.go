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

// KeycloakInstanceReference references a ManagedKeycloak instance with optional zone.
type KeycloakInstanceReference struct {
	// Name of the ManagedKeycloak instance.
	// +kubebuilder:validation:Required
	Name string `json:"name"`

	// Zone of the ManagedKeycloak instance. Defaults to the local cluster zone if unspecified.
	// +optional
	Zone string `json:"zone,omitempty"`
}

// KeycloakRestoreSpec defines the parameters for restoring a ManagedKeycloak instance.
// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="spec is immutable after creation"
// +kubebuilder:validation:XValidation:rule="has(self.pointInTime) != has(self.backupRef)",message="exactly one of pointInTime or backupRef must be specified"
type KeycloakRestoreSpec struct {
	// SourceKeycloakRef references the ManagedKeycloak instance whose backup/WAL is being restored.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="sourceKeycloakRef is immutable after creation"
	SourceKeycloakRef KeycloakInstanceReference `json:"sourceKeycloakRef"`

	// TargetKeycloakRef references the ManagedKeycloak instance receiving the restored database (defaults to SourceKeycloakRef for in-place recovery).
	// +optional
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="targetKeycloakRef is immutable after creation"
	TargetKeycloakRef *corev1.LocalObjectReference `json:"targetKeycloakRef,omitempty"`

	// PointInTime specifies the exact target timestamp for point-in-time recovery.
	// +optional
	PointInTime *metav1.Time `json:"pointInTime,omitempty"`

	// BackupRef specifies a discrete on-demand KeycloakBackup snapshot to restore from.
	// +optional
	BackupRef *corev1.LocalObjectReference `json:"backupRef,omitempty"`
}

// RestorePhase defines the execution phase of a restore operation.
// +kubebuilder:validation:Enum=Pending;InProgress;CloningDatabase;SwappingEndpoints;RollingBack;Succeeded;Failed
type RestorePhase string

// KeycloakRestoreStatus tracks the cloning, schema verification, and endpoint swap progress.
type KeycloakRestoreStatus struct {
	// Phase tracks the cloning, schema verification, and endpoint swap progress (Pending, InProgress, CloningDatabase, SwappingEndpoints, RollingBack, Succeeded, Failed).
	// +optional
	Phase RestorePhase `json:"phase,omitempty"`

	// RestoredPointInTime is the timestamp the database was restored to.
	// +optional
	RestoredPointInTime *metav1.Time `json:"restoredPointInTime,omitempty"`

	// CompleteTime is the timestamp when the restore operation was completed.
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
// +kubebuilder:printcolumn:name="SourceKeycloak",type=string,JSONPath=`.spec.sourceKeycloakRef.name`
// +kubebuilder:printcolumn:name="Phase",type=string,JSONPath=`.status.phase`
// +kubebuilder:printcolumn:name="RestoredPointInTime",type=date,JSONPath=`.status.restoredPointInTime`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// KeycloakRestore defines point-in-time and snapshot-based disaster recovery targeting a fresh cloned DBCluster.
type KeycloakRestore struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// The desired state of the KeycloakRestore.
	Spec KeycloakRestoreSpec `json:"spec,omitempty"`
	// The most recently observed status of the KeycloakRestore.
	Status KeycloakRestoreStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// KeycloakRestoreList contains a list of KeycloakRestore resources.
type KeycloakRestoreList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KeycloakRestore `json:"items"`
}

func init() {
	SchemeBuilder.Register(
		&KeycloakRestore{},
		&KeycloakRestoreList{},
	)
}
