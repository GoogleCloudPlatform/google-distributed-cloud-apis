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
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	corev1alpha1 "github.com/googlecloudplatform/google-distributed-cloud-apis/pkg/apis/core/v1alpha1"
)

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=orb
// +gdcloud:manifest:relevant=false,oc=iam
// +kubebuilder:printcolumn:name="Ready",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"
// +kubebuilder:printcolumn:name="Reason",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].reason"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
// Provides a system namespace resource that propagates the `ClusterRoleBinding`
// configuration to all user clusters within the organization.
// +genclient
type OrganizationRoleBinding struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   OrganizationRoleBindingSpec   `json:"spec,omitempty"`
	Status OrganizationRoleBindingStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// Contains a list of `OrganizationRoleBinding` resources.
type OrganizationRoleBindingList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []OrganizationRoleBinding `json:"items"`
}

// Defines the specification of the `OrganizationRoleBinding` object.
type OrganizationRoleBindingSpec struct {
	// The subjects of the `ClusterRoleBinding` resource to create in the cluster.
	Subjects []rbacv1.Subject `json:"subjects,omitempty"`

	// The `RoleRef` resource of the `ClusterRoleBinding` object to create in the
	// cluster.
	RoleRef rbacv1.RoleRef `json:"roleRef"`
}

// Defines the observed state of the `OrganizationRoleBinding` object.
type OrganizationRoleBindingStatus struct {
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// The name of the propagated `ClusterRoleBinding` resource in all user
	// clusters within the organization.
	PropagatedName string `json:"propagatedName,omitempty"`

	// The list of propagation statuses for the clusters. When properly
	// propagated, the list includes all clusters within the organization.
	Clusters []ClusterStatus `json:"clusters,omitempty"`

	// The most recent errors with the observed times included.
	ErrorStatus *corev1alpha1.ErrorStatus `json:"errorStatus,omitempty"`
}

func init() {
	SchemeBuilder.Register(&OrganizationRoleBinding{}, &OrganizationRoleBindingList{})
}
