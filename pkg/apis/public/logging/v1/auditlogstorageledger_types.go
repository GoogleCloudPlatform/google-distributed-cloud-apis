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
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Defines the lifecycle state of an audit log storage bucket.
// +kubebuilder:validation:Enum=Active;Closed;Deleted
type AuditBucketStatus string

const (
	// AuditBucketStatusActive marks the bucket that receives new audit logs.
	AuditBucketStatusActive AuditBucketStatus = "Active"
	// AuditBucketStatusClosed marks a rotated bucket that no longer receives logs.
	AuditBucketStatusClosed AuditBucketStatus = "Closed"
	// AuditBucketStatusDeleted marks an expired closed bucket whose backing Bucket CR was deleted.
	AuditBucketStatusDeleted AuditBucketStatus = "Deleted"
)

const (
	// AuditOngoingDate denotes an open-ended policy epoch or active bucket in the ledger.
	AuditOngoingDate = "Ongoing"
	// AuditSystemDefaultSourceCR identifies the baseline ledger policy synthesized from cluster defaults.
	AuditSystemDefaultSourceCR = "system-default"
	// KindAuditLogStorageLedger is the Kind name for AuditLogStorageLedger resources.
	KindAuditLogStorageLedger = "AuditLogStorageLedger"
	// ResourceAuditLogStorageLedgers is the plural resource name for AuditLogStorageLedger resources.
	ResourceAuditLogStorageLedgers = "auditlogstorageledgers"
)

// IsOngoingAuditDate reports whether val is empty or equals AuditOngoingDate (case-insensitive).
func IsOngoingAuditDate(val string) bool {
	return val == "" || strings.EqualFold(strings.TrimSpace(val), AuditOngoingDate)
}

// Records a single retention policy epoch in the ledger.
type RetentionPolicyHistoryEntry struct {
	// The UTC date (YYYY-MM-DD) when the policy took effect.
	EffectiveFrom string `json:"effectiveFrom"`

	// `Ongoing` or the UTC date (YYYY-MM-DD) when the policy ended.
	EffectiveTo string `json:"effectiveTo"`

	// The retention period in days for this policy epoch.
	RetentionDays int `json:"retentionDays"`

	// The UTC date (YYYY-MM-DD) when the earliest logs in this epoch expire.
	FirstExpiryDate string `json:"firstExpiryDate"`

	// `Ongoing` or the UTC date (YYYY-MM-DD) when the last logs in this epoch expire.
	LastExpiryDate string `json:"lastExpiryDate"`

	// The `AuditLogStorageLifecycle` resource or system default that established this policy.
	SourceCR string `json:"sourceCR"`

	// The justification provided for this policy epoch.
	// +optional
	Reason string `json:"reason,omitempty"`
}

// Records the state and retention bounds of a storage bucket in the ledger.
type BucketInventoryEntry struct {
	// The logical or Kubernetes `Bucket` resource name.
	BucketName string `json:"bucketName"`

	// The underlying object storage bucket identifier if different from `bucketName`.
	// +optional
	BucketRef string `json:"bucketRef,omitempty"`

	// The UTC date (YYYY-MM-DD) when this bucket began receiving logs.
	StartDate string `json:"startDate"`

	// `Ongoing` or the UTC date (YYYY-MM-DD) when this bucket stopped receiving logs.
	EndDate string `json:"endDate"`

	// The current lifecycle status of the bucket: `Active`, `Closed`, or `Deleted`.
	Status AuditBucketStatus `json:"status"`

	// The UTC date (YYYY-MM-DD) when the first logs in this bucket expire.
	FirstExpiryDate string `json:"firstExpiryDate"`

	// `Ongoing` or the UTC date (YYYY-MM-DD) when the final logs in this bucket expire.
	LastExpiryDate string `json:"lastExpiryDate"`

	// The UTC date (YYYY-MM-DD) when the expired closed bucket was deleted.
	// +optional
	DeletedOn string `json:"deletedOn,omitempty"`
}

// Defines the desired state of the `AuditLogStorageLedger` resource.
type AuditLogStorageLedgerSpec struct {
	// The audit log persona tracked by this singleton ledger. `io` is only allowed in the `infra-obs` namespace and `pa` is only allowed in the `platform-obs` namespace.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="spec.persona is immutable"
	Persona AuditPersona `json:"persona"`
}

// Defines the observed state of the `AuditLogStorageLedger` resource.
// +kubebuilder:validation:XValidation:rule="(has(self.retentionPolicyHistory) ? size(self.retentionPolicyHistory) : 0) >= (has(oldSelf.retentionPolicyHistory) ? size(oldSelf.retentionPolicyHistory) : 0)",message="retentionPolicyHistory is append-only and cannot shrink"
// +kubebuilder:validation:XValidation:rule="(has(self.bucketInventory) ? size(self.bucketInventory) : 0) >= (has(oldSelf.bucketInventory) ? size(oldSelf.bucketInventory) : 0)",message="bucketInventory is append-only and cannot shrink"
type AuditLogStorageLedgerStatus struct {
	// The append-only chronological log of retention policy epochs.
	// +optional
	// +listType=atomic
	RetentionPolicyHistory []RetentionPolicyHistoryEntry `json:"retentionPolicyHistory,omitempty"`

	// The append-only inventory of storage buckets across epochs.
	// +optional
	// +listType=atomic
	BucketInventory []BucketInventoryEntry `json:"bucketInventory,omitempty"`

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
// +kubebuilder:printcolumn:name="ActiveBucket",type="string",JSONPath=".status.bucketInventory[?(@.status=='Active')].bucketName"
// +kubebuilder:printcolumn:name="RetentionDays",type="integer",JSONPath=".status.retentionPolicyHistory[?(@.effectiveTo=='Ongoing')].retentionDays"
// +kubebuilder:printcolumn:name="EffectiveFrom",type="string",JSONPath=".status.retentionPolicyHistory[?(@.effectiveTo=='Ongoing')].effectiveFrom"
// +kubebuilder:printcolumn:name="SourceCR",type="string",JSONPath=".status.retentionPolicyHistory[?(@.effectiveTo=='Ongoing')].sourceCR"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
// +gdcloud:manifest:skipcodegen=true
// Defines the schema for the `AuditLogStorageLedger` API.
// This API is the controller-owned, append-only record of audit log retention
// epochs and storage buckets for one persona. Each persona has exactly one
// ledger: `audit-logs-loki-io` in `infra-obs` and `audit-logs-loki-pa` in
// `platform-obs`.
type AuditLogStorageLedger struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec AuditLogStorageLedgerSpec `json:"spec,omitempty"`

	// The observed state of the resource.
	// +optional
	Status AuditLogStorageLedgerStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// Contains a list of `AuditLogStorageLedger` resources.
type AuditLogStorageLedgerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []AuditLogStorageLedger `json:"items"`
}

func init() {
	SchemeBuilder.Register(&AuditLogStorageLedger{}, &AuditLogStorageLedgerList{})
}
