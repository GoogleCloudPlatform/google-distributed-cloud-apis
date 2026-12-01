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

// BackupPlanPhase represents the lifecycle phase of a KeycloakBackupPlan.
// +kubebuilder:validation:Enum=Pending;Ready;Paused;Error
type BackupPlanPhase string

// KeycloakBackupPlanSpec defines the desired backup policy for a ManagedKeycloak instance.
type KeycloakBackupPlanSpec struct {
	// KeycloakRef references the target ManagedKeycloak instance in the same namespace.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="keycloakRef is immutable after creation"
	KeycloakRef corev1.LocalObjectReference `json:"keycloakRef"`

	// RetentionDays specifies the retention duration for snapshots and WAL logs.
	// Valid range: 1 to 90 days. Defaults to 14 days (2 weeks).
	// +kubebuilder:default=14
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=90
	// +optional
	RetentionDays int32 `json:"retentionDays,omitempty"`

	// ExportSchedule is a standard cron expression specifying when automated logical database exports
	// are executed and replicated across zones for disaster recovery.
	// To prevent database I/O contention and storage churn, schedules must enforce an interval
	// of at least 1 hour (e.g. "0 * * * *", "0 */2 * * *", "0 2 * * *"). Sub-hourly intervals are disallowed.
	// Defaults to "0 2 * * *" (daily at 02:00 UTC).
	// +kubebuilder:default="0 2 * * *"
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:XValidation:rule="self == '' || self.matches('^[0-9]{1,2} .+')",message="exportSchedule must specify a fixed minute (0-59) to ensure an interval of at least 1 hour; sub-hourly intervals (e.g. */5) are disallowed"
	ExportSchedule string `json:"exportSchedule,omitempty"`

	// Paused temporarily suspends automated scheduled snapshots and exports.
	// +kubebuilder:default=false
	// +optional
	Paused bool `json:"paused,omitempty"`
}

// KeycloakBackupPlanStatus defines the observed state of the backup policy.
type KeycloakBackupPlanStatus struct {
	// Phase represents the BackupPlan state (Pending, Ready, Paused, Error).
	// +optional
	Phase BackupPlanPhase `json:"phase,omitempty"`

	// LastBackupTime is the timestamp of the most recent successful snapshot.
	// +optional
	LastBackupTime *metav1.Time `json:"lastBackupTime,omitempty"`

	// NextBackupTime is the scheduled timestamp for the next automated backup.
	// +optional
	NextBackupTime *metav1.Time `json:"nextBackupTime,omitempty"`

	// LastExportTime is the timestamp of the most recent successful logical database export.
	// +optional
	LastExportTime *metav1.Time `json:"lastExportTime,omitempty"`

	// NextExportTime is the scheduled timestamp for the next automated logical database export.
	// +optional
	NextExportTime *metav1.Time `json:"nextExportTime,omitempty"`

	// LastExportStatus indicates the status of the most recent export ("ExportPending", "ExportInProgress", "ExportComplete", "ExportFailed", "Paused", "Error").
	// +optional
	LastExportStatus string `json:"lastExportStatus,omitempty"`

	// EarliestRestorableTime is the beginning of the continuous point-in-time recovery window.
	// +optional
	EarliestRestorableTime *metav1.Time `json:"earliestRestorableTime,omitempty"`

	// LatestRestorableTime is the most recent point in time available for recovery.
	// +optional
	LatestRestorableTime *metav1.Time `json:"latestRestorableTime,omitempty"`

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
// +kubebuilder:printcolumn:name="Retention",type=integer,JSONPath=`.spec.retentionDays`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// KeycloakBackupPlan defines declarative configuration for automated periodic database snapshots and continuous WAL archiving.
type KeycloakBackupPlan struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// The desired state of the KeycloakBackupPlan.
	Spec KeycloakBackupPlanSpec `json:"spec,omitempty"`
	// The most recently observed status of the KeycloakBackupPlan.
	Status KeycloakBackupPlanStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// KeycloakBackupPlanList contains a list of KeycloakBackupPlan resources.
type KeycloakBackupPlanList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []KeycloakBackupPlan `json:"items"`
}

func init() {
	SchemeBuilder.Register(
		&KeycloakBackupPlan{},
		&KeycloakBackupPlanList{},
	)
}
