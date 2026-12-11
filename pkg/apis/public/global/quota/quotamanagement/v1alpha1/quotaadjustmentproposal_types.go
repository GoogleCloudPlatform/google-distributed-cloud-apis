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

// +genclient
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +gdcloud:manifest:relevant=false,oc=quota

// Represents a request to change a quota value for an organization or project.
type QuotaAdjustmentProposal struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Defines the desired state of the QuotaAdjustmentProposal.
	Spec QuotaAdjustmentProposalSpec `json:"spec"`

	// Defines the observed state of the QuotaAdjustmentProposal.
	Status QuotaAdjustmentProposalStatus `json:"status,omitempty"`
}

// Identifies a QuotaValue.
type QuotaValueIdentifier struct {
	// The name of the QuotaValue.
	Name string `json:"name"`
	// The namespace of the QuotaValue.
	Namespace string `json:"namespace"`
}

// Defines the desired state of the QuotaAdjustmentProposal.
// +kubebuilder:validation:XValidation:rule="!has(oldSelf.dimensionMap) || has(self.dimensionMap)", message="DimensionMap cannot be unset (set to null) after it has been defined"
type QuotaAdjustmentProposalSpec struct {
	// The identifier of the QuotaValue to be adjudicated and provisioned.
	QuotaValue QuotaValueIdentifier `json:"quotaValue"`

	// The identifier of the quota that this adjustment proposal applies to.
	Quota QuotaIdentifier `json:"quota"`

	// The dimension combination of the quota adjustment proposal to be adjudicated. The key of the map is the name of a dimension, such as region, zone, network_id, and the value of the map is the dimension value.
	// +listType=map
	// +listMapKey=name
	// +optional
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="DimensionMap cannot be changed once set"
	// +kubebuilder:validation:MaxItems=64
	DimensionMap []Dimension `json:"dimensionMap,omitempty"`

	// The requested quota value.
	RequestedValue int64 `json:"requestedValue"`
}

// +kubebuilder:object:root=true

// Represents a list of QuotaAdjustmentProposals.
type QuotaAdjustmentProposalList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	// List of QuotaAdjustmentProposals.
	Items []QuotaAdjustmentProposal `json:"items"`
}

// Defines the observed state of the QuotaAdjustmentProposal.
type QuotaAdjustmentProposalStatus struct {
	// Conditions represent the latest available observations of the QuotaAdjustmentProposal's current state.
	// +listType=map
	// +listMapKey=type
	// +patchStrategy=merge
	// +patchMergeKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
	// The granted quota value. It may be different from the desired quota value in spec.
	// +optional
	GrantedValue *int64 `json:"grantedValue,omitempty"`
	// The state of the quota adjustment proposal.
	State QuotaAdjustmentProposalStateType `json:"state"`
}

// Defines the state of a QuotaAdjustmentProposal.
// When the state is Pending, the quota adjustment proposal is in unready condition.
// When the state is Approved, PartiallyApproved, Denied, or Cancelled, the quota adjustment proposal is in ready condition.
// +kubebuilder:validation:Enum=Pending;Approved;PartiallyApproved;Denied;Cancelled
type QuotaAdjustmentProposalStateType string

const (
	// QuotaAdjustmentProposalPending means the proposal is awaiting adjudication.
	// After an adjudication decision is made and fulfilled, it will transit into Approved, PartiallyApproved, or Denied.
	QuotaAdjustmentProposalPending QuotaAdjustmentProposalStateType = "Pending"
	// The quota adjustment proposal is fully approved and the desired quota value is provisioned.
	QuotaAdjustmentProposalApproved QuotaAdjustmentProposalStateType = "Approved"
	// The quota adjustment proposal is partially approved and a quota value less than the desired quota value is provisioned.
	QuotaAdjustmentProposalPartiallyApproved QuotaAdjustmentProposalStateType = "PartiallyApproved"
	// The quota adjustment proposal is denied. The quota value is not changed.
	QuotaAdjustmentProposalDenied QuotaAdjustmentProposalStateType = "Denied"
	// The quota adjustment proposal is cancelled. Any future decision made for this proposal will be rejected.
	QuotaAdjustmentProposalCancelled QuotaAdjustmentProposalStateType = "Cancelled"
)

func init() {
	SchemeBuilder.Register(&QuotaAdjustmentProposal{}, &QuotaAdjustmentProposalList{})
}
