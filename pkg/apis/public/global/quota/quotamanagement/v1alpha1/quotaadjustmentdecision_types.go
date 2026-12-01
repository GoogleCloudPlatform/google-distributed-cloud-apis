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
// +kubebuilder:printcolumn:name="Proposal",type=string,JSONPath=`.spec.proposalName`
// +kubebuilder:printcolumn:name="QuotaValue",type=string,JSONPath=`.spec.quotaValueName`
// +kubebuilder:printcolumn:name="Requested",type=integer,JSONPath=`.spec.requestedValue`
// +kubebuilder:printcolumn:name="Granted",type=integer,JSONPath=`.spec.grantedValue`
// +kubebuilder:printcolumn:name="Decision",type=string,JSONPath=`.spec.state`
// +gdcloud:manifest:relevant=false,oc=quota
// Represents an adjudicator's decision on a Pending QuotaAdjustmentProposal.
type QuotaAdjustmentDecision struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	// Defines the desired state of the QuotaAdjustmentDecision.
	Spec QuotaAdjustmentDecisionSpec `json:"spec,omitempty"`
	// Defines the observed state of the QuotaAdjustmentDecision.
	Status QuotaAdjustmentDecisionStatus `json:"status,omitempty"`
}

// Defines the adjudication decision state of a QuotaAdjustmentDecision.
// +kubebuilder:validation:Enum=Granted;PartiallyGranted;Denied
type DecisionStateType string

const (
	// DecisionStateGranted indicates the requested quota value is fully granted.
	DecisionStateGranted DecisionStateType = "Granted"
	// DecisionStatePartiallyGranted indicates a quota value between the current granted value and the requested value is granted.
	DecisionStatePartiallyGranted DecisionStateType = "PartiallyGranted"
	// DecisionStateDenied indicates the quota adjustment proposal is denied and the granted value remains unchanged.
	DecisionStateDenied DecisionStateType = "Denied"
)

// Defines the desired state of the QuotaAdjustmentDecision.
type QuotaAdjustmentDecisionSpec struct {
	// Name of the target QuotaAdjustmentProposal in the same namespace.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="proposalName is immutable"
	ProposalName string `json:"proposalName"`
	// Name of the target QuotaValue in the same namespace (must match the proposal).
	// +kubebuilder:validation:MinLength=1
	QuotaValueName string `json:"quotaValueName"`
	// The identifier of the quota (must match the proposal).
	Quota QuotaIdentifier `json:"quota"`
	// The dimension combination (must match the proposal).
	// +listType=map
	// +listMapKey=name
	// +optional
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MaxItems=64
	DimensionMap []Dimension `json:"dimensionMap,omitempty"`
	// The requested quota value from the proposal (must match the proposal).
	RequestedValue int64 `json:"requestedValue"`
	// The quota value granted by the adjudicator. Required to equal requestedValue when state is Granted; must be between current grantedValue and requestedValue when PartiallyGranted.
	// +optional
	GrantedValue int64 `json:"grantedValue,omitempty"`
	// The adjudication decision: Granted, PartiallyGranted, or Denied.
	State DecisionStateType `json:"state"`
	// Optional human-readable explanation for the decision for example, capacity constraints.
	// +optional
	StateDetail string `json:"stateDetail,omitempty"`
}

// +kubebuilder:object:root=true
// Represents a list of QuotaAdjustmentDecisions.
type QuotaAdjustmentDecisionList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	// List of QuotaAdjustmentDecisions.
	Items []QuotaAdjustmentDecision `json:"items"`
}

// Defines the observed state of the QuotaAdjustmentDecision.
type QuotaAdjustmentDecisionStatus struct {
	// Conditions represent the latest available observations of the QuotaAdjustmentDecision's current state.
	// +listType=map
	// +listMapKey=type
	// +patchStrategy=merge
	// +patchMergeKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
	// The most recent generation observed by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
}

func init() {
	SchemeBuilder.Register(&QuotaAdjustmentDecision{}, &QuotaAdjustmentDecisionList{})
}
