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
)

// Defines the desired
// state of the `ProtectedApplicationGroup` resource.
type ProtectedApplicationGroupSpec struct {
	// An ordered list of `ProtectedApplication` resources that require
	// backup consistency between each other.
	// The ordering of these applications determines the quiesce or unquiesce
	// orders. The first application will quiesce first and un-quiesce last.
	//
	// For example:
	// the order of execution
	// 1)     quiesce app_1
	// 2)     quiesce app_2
	//        .......
	// N)     quiesce app_N
	//
	//  [Volume Backup/Snapshot for all app_1..app_N]
	//
	// N+1)   un-quiesce app_N
	// N+2)   un-quiesce app_N-1
	//        .......
	// 2N-1)  un-quiesce app_2
	// 2N)    un-quiesce app_1
	//
	// The `ProtectedApplication` resources referenced here must be in the same namespace
	// as this group.
	// +kubebuilder:validation:Required
	Applications []string `json:"applications"`
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:storageversion
// +gdcloud:manifest:relevant=false,oc=back

// Defines the schema for the `ProtectedApplicationGroup` API.
type ProtectedApplicationGroup struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec ProtectedApplicationGroupSpec `json:"spec,omitempty"`
}

// +kubebuilder:object:root=true

// Contains a list of `ProtectedApplicationGroup` resources.
type ProtectedApplicationGroupList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ProtectedApplicationGroup `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ProtectedApplicationGroup{}, &ProtectedApplicationGroupList{})
}
