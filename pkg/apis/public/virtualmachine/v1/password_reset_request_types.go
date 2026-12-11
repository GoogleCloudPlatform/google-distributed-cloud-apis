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
	"fmt"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	corev1alpha1 "github.com/googlecloudplatform/google-distributed-cloud-apis/pkg/apis/core/v1alpha1"
)

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName={vmpasswordresetrequest, vmpasswordresetrequests}
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.state"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:printcolumn:name="VM",type="string",JSONPath=".spec.vmName"
// +kubebuilder:printcolumn:name="User",type="string",JSONPath=".spec.user"
// Represents a password reset request for a given VM.
// +gdcloud:manifest:relevant=false,oc=vmm
// +genclient
type VirtualMachinePasswordResetRequest struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              VirtualMachinePasswordResetRequestSpec   `json:"spec"`
	Status            VirtualMachinePasswordResetRequestStatus `json:"status,omitempty"`
}

// Defines the `VirtualMachinePasswordResetRequest` specification.
type VirtualMachinePasswordResetRequestSpec struct {
	// The name of the VM to request a password reset.
	// This field is immutable and cannot be updated after creating a password reset request.
	VMName string `json:"vmName"`
	// The name of the user to perform the password reset for a specified VM.
	// This field is immutable and cannot be updated after creating a password reset request.
	User string `json:"user"`
	// The public key to encrypt the new password for a VM.
	// This field is immutable and cannot be updated after creating a password reset request.
	PublicKey string `json:"publicKey"`
}

// Defines the state of a `VirtualMachinePasswordResetRequest` resource.
type VirtualMachinePasswordResetRequestState string

// VirtualMachinePasswordResetRequestTransitionKey represents a transition key for VirtualMachinePasswordResetRequest.
type VirtualMachinePasswordResetRequestTransitionKey string

const (
	// A field that specifies the request is in the configured state.
	VMPasswordResetRequestStateConfigured VirtualMachinePasswordResetRequestState = "configured"
	// A field that specifies the request is in the pending state.
	VMPasswordResetRequestStatePending VirtualMachinePasswordResetRequestState = "pending"
	// A field that specifies the request is in the failed state.
	VMPasswordResetRequestStateFailed VirtualMachinePasswordResetRequestState = "failed"

	// Deprecated: ConditionTypeVMPasswordResetRequestReady is legacy. Use ConditionTypeVMPRRSucceeded instead.
	ConditionTypeVMPasswordResetRequestReady = "Ready"

	// ConditionTypeVMPRRSucceeded indicates whether the password reset request has succeeded.
	ConditionTypeVMPRRSucceeded = "Succeeded"
	// ConditionReasonVMPRRConfigured indicates the password reset request has been processed and new password generated.
	ConditionReasonVMPRRConfigured = "RequestConfigured"
	// ConditionReasonVMPRRFailed indicates the password reset request failed.
	ConditionReasonVMPRRFailed = "RequestFailed"
	// ConditionReasonVMPRRPending indicates the password reset request is pending.
	ConditionReasonVMPRRPending = "RequestPending"
	// ConditionReasonVMPRRVMNotFound indicates the targeted VirtualMachine was not found.
	ConditionReasonVMPRRVMNotFound = "VirtualMachineNotFound"
	// ConditionReasonVMPRRGuestEnvironmentNotEnabled indicates guest environment access is not enabled on the VM.
	ConditionReasonVMPRRGuestEnvironmentNotEnabled = "GuestEnvironmentNotEnabled"
	// ConditionReasonVMPRRGuestEnvironmentDisabled indicates guest environment access is disabled.
	ConditionReasonVMPRRGuestEnvironmentDisabled = "GuestEnvironmentDisabled"
	// ConditionReasonVMPRRGuestEnvironmentPending indicates guest environment setup is pending.
	ConditionReasonVMPRRGuestEnvironmentPending = "GuestEnvironmentPending"
	// ConditionReasonVMPRRGuestEnvironmentBeingDisabled indicates guest environment is currently being disabled.
	ConditionReasonVMPRRGuestEnvironmentBeingDisabled = "GuestEnvironmentBeingDisabled"
	// ConditionReasonVMPRRAccessManagementDisabled indicates access management is disabled.
	ConditionReasonVMPRRAccessManagementDisabled = "AccessManagementDisabled"
	// ConditionReasonVMPRRInvalidKeyFormat indicates the public key format is invalid.
	ConditionReasonVMPRRInvalidKeyFormat = "InvalidKeyFormat"
	// ConditionReasonVMPRRAccessManagementNotReady indicates access management state is not ready.
	ConditionReasonVMPRRAccessManagementNotReady = "AccessManagementStateNotReady"
	// ConditionReasonVMPRRRpcFailure indicates gRPC communication with the guest agent failed.
	ConditionReasonVMPRRRpcFailure = "RpcFailure"
	// ConditionReasonVMPRRSyncFailed indicates guest agent failed to sync password reset request.
	ConditionReasonVMPRRSyncFailed = "SyncFailed"

	// Applies to operations that exceed their expected duration. These are reported on
	// ConditionTypeVMPRRSucceeded with metav1.ConditionUnknown, because the operation has not
	// definitively failed; it is still being retried and may yet succeed.
	ConditionReasonVMPRRCreationUnusuallyDelayed = "CreationUnusuallyDelayed"
	ConditionReasonVMPRRDeletionUnusuallyDelayed = "DeletionUnusuallyDelayed"
)

// VirtualMachinePasswordResetRequestTransitionTime represents a transition time with a key for password reset requests.
type VirtualMachinePasswordResetRequestTransitionTime struct {
	// Transition is the transition key.
	// +kubebuilder:validation:Required
	Transition VirtualMachinePasswordResetRequestTransitionKey `json:"transition"`

	// Time is the last transition time.
	// +kubebuilder:validation:Required
	Time metav1.MicroTime `json:"time"`
}

// Describes the status of the `VirtualMachinePasswordResetRequest` resource.
type VirtualMachinePasswordResetRequestStatus struct {
	// The state of the `VirtualMachinePasswordResetRequest` resource.
	State VirtualMachinePasswordResetRequestState `json:"state,omitempty"`
	// The reason for the current status of the resource.
	Reason string `json:"reason,omitempty"`
	// A field that provides additional information for the current status.
	Message string `json:"message,omitempty"`
	// Details of observed state.
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
	// Last transition time of each transition key.
	// +optional
	// +listType=map
	// +listMapKey=transition
	TransitionTime []VirtualMachinePasswordResetRequestTransitionTime `json:"transitionTime,omitempty"`
	// A field that specifies the time when the request processed.
	ProcessedAt metav1.Time `json:"processedAt,omitempty"`
	// The new password encrypted using the public
	// key provided in the request and encoded using base64.
	// To decrypt the password, use base64 to decode the string
	// and decrypt the result using RSA decryption.
	EncryptedPassword string `json:"encryptedPassword,omitempty"`
	// A list of any errors that occurred during the reconciliation of this resource.
	// +optional
	// Deprecated: Errors is deprecated. Please use ErrorStatus instead.
	Errors []VMMError `json:"errors,omitempty"`
	// ErrorStatus contains any errors that occurred during the reconciliation of this resource.
	// +optional
	ErrorStatus *corev1alpha1.ErrorStatus `json:"errorStatus,omitempty"`
}

// VirtualMachinePasswordResetRequestConditionTransitionKey returns a transition key formatted as conditionType/conditionReason.
func VirtualMachinePasswordResetRequestConditionTransitionKey(conditionType, conditionReason string) VirtualMachinePasswordResetRequestTransitionKey {
	return VirtualMachinePasswordResetRequestTransitionKey(fmt.Sprintf("%s/%s", conditionType, conditionReason))
}

// GetTransitionTime returns the transition time for the specified key if present.
func (s *VirtualMachinePasswordResetRequestStatus) GetTransitionTime(key VirtualMachinePasswordResetRequestTransitionKey) (metav1.MicroTime, bool) {
	for _, t := range s.TransitionTime {
		if t.Transition == key {
			return t.Time, true
		}
	}
	return metav1.MicroTime{}, false
}

// SetTransitionTime sets or updates the transition time for the specified key.
func (s *VirtualMachinePasswordResetRequestStatus) SetTransitionTime(key VirtualMachinePasswordResetRequestTransitionKey, t metav1.MicroTime) {
	for i, tt := range s.TransitionTime {
		if tt.Transition == key {
			s.TransitionTime[i].Time = t
			return
		}
	}
	s.TransitionTime = append(s.TransitionTime, VirtualMachinePasswordResetRequestTransitionTime{
		Transition: key,
		Time:       t,
	})
}

// +kubebuilder:object:root=true
// Contains a list of `VirtualMachinePasswordResetRequest` resources.
type VirtualMachinePasswordResetRequestList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []VirtualMachinePasswordResetRequest `json:"items"`
}

func init() {
	SchemeBuilder.Register(&VirtualMachinePasswordResetRequest{}, &VirtualMachinePasswordResetRequestList{})
}
