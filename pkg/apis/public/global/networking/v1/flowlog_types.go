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

	globalv1alpha1 "github.com/googlecloudplatform/google-distributed-cloud-apis/pkg/apis/common/global/v1alpha1"
	networkingv1 "github.com/googlecloudplatform/google-distributed-cloud-apis/pkg/apis/public/networking/v1"
)

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=fl
// +kubebuilder:printcolumn:name="Start",type="string",JSONPath=".metadata.annotations['networking\\.global\\.gdc\\.goog/global-flow-log-start-time']"
// +kubebuilder:printcolumn:name="End",type="string",JSONPath=".metadata.annotations['networking\\.global\\.gdc\\.goog/global-flow-log-end-time']"
// +gdcloud:manifest:relevant=false,oc=unet
// `FlowLog` contains the API schema.
type FlowLog struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// The desired configuration for `FlowLog` resource.
	Spec networkingv1.FlowLogSpec `json:"spec,omitempty"`

	// The observed state for `FlowLog` resource.
	Status FlowLogStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// `FlowLogList` defines a list of `FlowLog` resources.
type FlowLogList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []FlowLog `json:"items"`
}

// `FlowLogStatus` defines the observed state of a `FlowLog` resource.
type FlowLogStatus struct {
	globalv1alpha1.MuxStatus `json:",inline"`

	// The list of zone statuses where the resource is rolled out to.
	// +listType=map
	// +listMapKey=name
	Zones []FlowLogZoneStatus `json:"zones,omitempty"`
}

// `FlowLogZoneStatus` provides the status of a flow log rolling out.
type FlowLogZoneStatus struct {
	globalv1alpha1.ZoneStatus `json:",inline"`

	// The reconciliation status of the replica collected from the zone.
	ReplicaStatus networkingv1.FlowLogStatus `json:"replicaStatus,omitempty"`
}

func init() {
	SchemeBuilder.Register(
		&FlowLog{},
		&FlowLogList{},
	)
}
