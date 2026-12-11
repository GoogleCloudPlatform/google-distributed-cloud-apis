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
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Defines the audit log persona.
// +kubebuilder:validation:Enum=io;pa
type AuditPersona string

const (
	// AuditPersonaIO is the Infrastructure Operator audit log persona.
	AuditPersonaIO AuditPersona = "io"
	// AuditPersonaPA is the Platform Administrator audit log persona.
	AuditPersonaPA AuditPersona = "pa"
)

const (
	// AuditLifecycleIONamespace is the only namespace that may hold
	// Infrastructure Operator lifecycle and ledger resources.
	AuditLifecycleIONamespace = "infra-obs"
	// AuditLifecyclePANamespace is the only namespace that may hold
	// Platform Administrator lifecycle and ledger resources.
	AuditLifecyclePANamespace = "platform-obs"

	// AuditLedgerNameIO is the singleton ledger name for the IO persona. It
	// matches the IO audit Loki stack name.
	AuditLedgerNameIO = "audit-logs-loki-io"
	// AuditLedgerNamePA is the singleton ledger name for the PA persona. It
	// matches the PA audit Loki stack name.
	AuditLedgerNamePA = "audit-logs-loki-pa"
)

// LedgerNamespaceForPersona returns the namespace that holds the lifecycle
// and ledger resources of persona, or "" for an unknown persona.
func LedgerNamespaceForPersona(persona AuditPersona) string {
	switch persona {
	case AuditPersonaIO:
		return AuditLifecycleIONamespace
	case AuditPersonaPA:
		return AuditLifecyclePANamespace
	default:
		return ""
	}
}

// ExpectedPersonaForNamespace returns the only persona allowed in namespace.
// The boolean is false when namespace may not hold audit lifecycle resources.
func ExpectedPersonaForNamespace(namespace string) (AuditPersona, bool) {
	switch namespace {
	case AuditLifecycleIONamespace:
		return AuditPersonaIO, true
	case AuditLifecyclePANamespace:
		return AuditPersonaPA, true
	default:
		return "", false
	}
}

// SingletonLedgerNameForPersona returns the only allowed ledger name for
// persona, or "" for an unknown persona.
func SingletonLedgerNameForPersona(persona AuditPersona) string {
	switch persona {
	case AuditPersonaIO:
		return AuditLedgerNameIO
	case AuditPersonaPA:
		return AuditLedgerNamePA
	default:
		return ""
	}
}

// Defines the lifecycle phase of an `AuditLogStorageLifecycle` resource.
// +kubebuilder:validation:Enum=PendingCutover;Completed;Failed
type AuditLogStorageLifecyclePhase string

const (
	// AuditLogStorageLifecyclePhasePendingCutover means the cutover is scheduled.
	AuditLogStorageLifecyclePhasePendingCutover AuditLogStorageLifecyclePhase = "PendingCutover"
	// AuditLogStorageLifecyclePhaseCompleted means the cutover took effect.
	AuditLogStorageLifecyclePhaseCompleted AuditLogStorageLifecyclePhase = "Completed"
	// AuditLogStorageLifecyclePhaseFailed means the cutover will never take effect.
	AuditLogStorageLifecyclePhaseFailed AuditLogStorageLifecyclePhase = "Failed"
)

const (
	// MinAuditRetentionDays is the minimum allowed audit log retention period in days.
	MinAuditRetentionDays = 2
	// MaxAuditRetentionDays is the maximum allowed audit log retention period in days.
	MaxAuditRetentionDays = 3652

	// DefaultAuditMinCutoverLeadDays is the default minimum calendar-day lead before cutover.
	DefaultAuditMinCutoverLeadDays = 2
	// DefaultAuditPreCutoverWindow is the default pre-cutover provisioning and freeze window.
	DefaultAuditPreCutoverWindow = 24 * time.Hour

	// KindAuditLogStorageLifecycle is the Kind name for AuditLogStorageLifecycle resources.
	KindAuditLogStorageLifecycle = "AuditLogStorageLifecycle"
	// ResourceAuditLogStorageLifecycles is the plural resource name for AuditLogStorageLifecycle resources.
	ResourceAuditLogStorageLifecycles = "auditlogstoragelifecycles"

	// AuditLifecycleConditionReady is the Ready condition type on AuditLogStorageLifecycle resources.
	AuditLifecycleConditionReady = "Ready"

	// ReasonUnsupportedPersona indicates the requested audit persona does not exist on the cluster.
	ReasonUnsupportedPersona = "UnsupportedPersonaForCluster"
	// ReasonInvalidNamespaceForPersona indicates the resource namespace does not match spec.persona.
	ReasonInvalidNamespaceForPersona = "InvalidNamespaceForPersona"
	// ReasonUnsupportedClusterStorageMode indicates the cluster runs in single-tenant or non-object-storage mode.
	ReasonUnsupportedClusterStorageMode = "UnsupportedClusterStorageMode"
	// ReasonPendingCutover indicates the cutover is scheduled and awaiting the pre-cutover provisioning window.
	ReasonPendingCutover = "PendingCutover"
	// ReasonConflictingPendingLifecycle indicates another non-terminal lifecycle
	// resource for the same persona owns the pending cutover.
	ReasonConflictingPendingLifecycle = "ConflictingPendingLifecycle"
	// ReasonConflictingCutover indicates the lifecycle cutover date conflicts
	// with an existing or later epoch in the append-only audit ledger.
	ReasonConflictingCutover = "ConflictingCutover"
	// ReasonBucketProvisioningPendingReady indicates the rotated bucket CR was created and is awaiting readiness.
	ReasonBucketProvisioningPendingReady = "BucketProvisioningPendingReady"
	// ReasonWaitingForBucketRBACPropagation indicates RBAC was granted for the rotated bucket and S3 IAM propagation is settling.
	ReasonWaitingForBucketRBACPropagation = "WaitingForBucketRBACPropagation"
	// ReasonBucketNotReady indicates the rotated bucket is not ready inside the pre-cutover window.
	ReasonBucketNotReady = "BucketNotReady"
	// ReasonCutoverStagedPendingMidnight indicates the ledger and Loki schema are staged and awaiting 00:00 UTC cutover.
	ReasonCutoverStagedPendingMidnight = "CutoverStagedPendingMidnight"
	// ReasonCutoverDeferredPastStagingWindow indicates an unstaged cutover passed the staging deadline and was deferred.
	ReasonCutoverDeferredPastStagingWindow = "CutoverDeferredPastStagingWindow"
	// ReasonMissedCutoverWindow indicates an unstaged cutover missed the staging deadline under the fail policy.
	ReasonMissedCutoverWindow = "MissedCutoverWindow"
	// ReasonCutoverCompleted indicates the audit storage cutover completed at or after 00:00 UTC.
	ReasonCutoverCompleted = "CutoverCompleted"
)

// Defines the desired state of the `AuditLogStorageLifecycle` resource.
type AuditLogStorageLifecycleSpec struct {
	// The target audit log persona. `io` is only allowed in the `infra-obs` namespace and `pa` is only allowed in the `platform-obs` namespace.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="spec.persona is immutable"
	Persona AuditPersona `json:"persona"`

	// The desired retention period in days.
	// +optional
	// +kubebuilder:validation:Minimum=2
	// +kubebuilder:validation:Maximum=3652
	RetentionDays *int `json:"retentionDays,omitempty"`

	// The UTC date (YYYY-MM-DD) when the new retention policy takes effect. Defaults to the creation date plus two days if omitted.
	// +optional
	// +kubebuilder:validation:Pattern="^[0-9]{4}-[0-9]{2}-[0-9]{2}$"
	CutoverDate string `json:"cutoverDate,omitempty"`

	// The operator justification for this lifecycle change.
	// +optional
	// +kubebuilder:validation:MaxLength=1024
	Reason string `json:"reason,omitempty"`
}

// Defines the observed state of the `AuditLogStorageLifecycle` resource.
type AuditLogStorageLifecycleStatus struct {
	// The current lifecycle phase: `PendingCutover`, `Completed`, or `Failed`.
	// +optional
	Phase AuditLogStorageLifecyclePhase `json:"phase,omitempty"`

	// The target storage bucket associated with this lifecycle request.
	// +optional
	BucketName string `json:"bucketName,omitempty"`

	// The resolved UTC date (YYYY-MM-DD) when cutover occurs.
	// +optional
	CutoverDate string `json:"cutoverDate,omitempty"`

	// The first UTC date (YYYY-MM-DD) when logs under this policy expire.
	// +optional
	FirstExpiryDate string `json:"firstExpiryDate,omitempty"`

	// The latest available observations of the resource state.
	// +optional
	// +listType=map
	// +listMapKey=type
	// +patchMergeKey=type
	// +patchStrategy=merge
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type"`
}

// +genclient
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +kubebuilder:validation:XValidation:rule="self.metadata.name.size() <= 63",message="metadata.name must be at most 63 characters"
// +kubebuilder:printcolumn:name="Persona",type="string",JSONPath=".spec.persona"
// +kubebuilder:printcolumn:name="RetentionDays",type="integer",JSONPath=".spec.retentionDays"
// +kubebuilder:printcolumn:name="CutoverDate",type="string",JSONPath=".status.cutoverDate"
// +kubebuilder:printcolumn:name="Phase",type="string",JSONPath=".status.phase"
// +kubebuilder:printcolumn:name="BucketName",type="string",JSONPath=".status.bucketName"
// +kubebuilder:printcolumn:name="Reason",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].reason"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
// +gdcloud:manifest:skipcodegen=true
// Defines the schema for the `AuditLogStorageLifecycle` API.
// This API schedules an audit log retention change and the matching storage
// bucket rotation for one persona. The namespace selects the persona:
// `infra-obs` holds Infrastructure Operator requests and `platform-obs` holds
// Platform Administrator requests. Kubernetes CEL rules can't read
// `metadata.namespace`, so the admission webhook enforces the pairing.
type AuditLogStorageLifecycle struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec AuditLogStorageLifecycleSpec `json:"spec,omitempty"`

	// The observed state of the resource.
	// +optional
	Status AuditLogStorageLifecycleStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// Contains a list of `AuditLogStorageLifecycle` resources.
type AuditLogStorageLifecycleList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AuditLogStorageLifecycle `json:"items"`
}

func init() {
	SchemeBuilder.Register(&AuditLogStorageLifecycle{}, &AuditLogStorageLifecycleList{})
}
