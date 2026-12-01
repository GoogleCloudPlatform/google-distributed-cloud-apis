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
// +gdcloud:manifest:relevant=false,oc=obj

// Specifies the value of a quota in a specific quota dimension combination. Note: this is based off the QUOTA OC's CRD.
type ObjectQuotaValue struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ObjectQuotaValueSpec   `json:"spec,omitempty"`
	Status ObjectQuotaValueStatus `json:"status,omitempty"`
}

// +kubebuilder:validation:XValidation:rule="(has(self.dimensionMap) ? self.dimensionMap : []) == (has(oldSelf.dimensionMap) ? oldSelf.dimensionMap : [])", message="DimensionMap is immutable"
type ObjectQuotaValueSpec struct {
	// The identifier of the quota that this quota value applies to.
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="Quota identifier is immutable"
	Quota QuotaIdentifier `json:"quota"`

	// The dimension combination that this quota value resource applies to. The Dimension.Name is the name of a dimension, such as region, zone, network_id, and the Dimension.Value is the dimension value.
	// The ObjectQuotaDefinition defines the valid list of quota.Dimension that can be specified. This ObjectQuotaValue can refer to any combination of those valid quota.Dimension, or none. Any quota.Dimension that IS specified in the ObjectQuotaDefinition but is NOT specified here in the ObjectQuotaValue is treated as a "wildcard" - in other words, any value is considered valid for that quota.Dimension.
	//
	// ex: ObjectQuotaDefinition defines a quota.Quota with Dimensions "bucket_name, workload_type". Next, this ObjectQuotaValue specifies a quota.Dimension with name "bucket_name" and value "my-bucket".
	//
	//    In this case, the ObjectQuotaValue will apply _only_ to a bucket with the name "my-bucket" but to _any_ workload type.
	// +listType=map
	// +listMapKey=name
	// +optional
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:MaxItems=64
	DimensionMap []Dimension `json:"dimensionMap,omitempty"`

	// The desired quota value.
	Value int64 `json:"value"`
}

type ObjectQuotaValueStatus struct {
	// +optional
	GrantedValue int64 `json:"grantedValue,omitempty"`

	// +optional
	State StateType `json:"state,omitempty"`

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

// +kubebuilder:object:root=true
// Represents a list of QuotaValues
type ObjectQuotaValueList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ObjectQuotaValue `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ObjectQuotaValue{}, &ObjectQuotaValueList{})
}

type QuotaIdentifier struct {
	// The API group for which the quota is defined. It corresponds to the service name of a OnePlatform config.
	Group string `json:"group"`

	// The name of the quota this quota value resource is for.
	Name string `json:"name"`
}

// Represents a dimension of a quota.
type Dimension struct {
	// The name of a dimension, such as region, zone, network_id
	Name string `json:"name"`

	// The value of the dimension.
	Value string `json:"value"`
}

// +kubebuilder:validation:Enum=Pending;Granted;PartiallyGranted;Denied
type StateType string

const (
	StateTypePending          StateType = "Pending"
	StateTypeGranted          StateType = "Granted"
	StateTypePartiallyGranted StateType = "PartiallyGranted"
	StateTypeDenied           StateType = "Denied"
)
