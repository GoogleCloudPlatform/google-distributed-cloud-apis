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

	networkingv1 "github.com/googlecloudplatform/google-distributed-cloud-apis/pkg/apis/public/networking/v1"
)

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=flreplica
// +gdcloud:manifest:relevant=false,oc=unet,component=networking,entities="flow-logs"
// +gdcloud:manifest:verbs=describe;list
// +gdcloud:manifest:rbac="describe,list:flowlog-admin,flowlog-viewer"
// +gdcloud:manifest:skipcodegen=true
// `FlowLogReplica` represents `FlowLog` resources that are synced to a particular zonal API server.
type FlowLogReplica struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// The desired configuration for `FlowLog` resource.
	Spec networkingv1.FlowLogSpec `json:"spec,omitempty"`

	// The observed state for `FlowLog` resource.
	Status networkingv1.FlowLogStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// `FlowLogReplicaList` defines a list of `FlowLogReplica` resources.
type FlowLogReplicaList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []FlowLogReplica `json:"items"`
}

func init() {
	SchemeBuilder.Register(
		&FlowLogReplica{},
		&FlowLogReplicaList{},
	)
}
