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
	networkingv1 "github.com/googlecloudplatform/google-distributed-cloud-apis/pkg/apis/public/networking/v1"
)

// Defines the desired state of a global `FlowGenerator` resource. The
// specification is immutable after creation. If `sourceEndpoint` is unset or
// uses `ip`, `destinationEndpoint` must use `ip`.
// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="FlowGenerator specification is immutable and cannot be changed after creation."
// +kubebuilder:validation:XValidation:rule="(has(self.sourceEndpoint) && has(self.sourceEndpoint.resourceRef)) || !has(self.destinationEndpoint.resourceRef)",message="If sourceEndpoint is empty or is an IP, destinationEndpoint.resourceRef cannot be set (destination must be an IP)."
type FlowGeneratorSpec struct {
	// The source endpoint from where the network flows are generated. If it is
	// unset or uses `ip`, `destinationEndpoint` must be the VIP of a global
	// external load balancer, and the `FlowGenerator` runs in every zone.
	// +kubebuilder:validation:Optional
	SourceEndpoint *FlowEndpointSelector `json:"sourceEndpoint,omitempty"`

	// The destination endpoint that receives the generated network flows.
	// +kubebuilder:validation:Required
	DestinationEndpoint FlowEndpointSelector `json:"destinationEndpoint"`

	// The configuration profile defining the characteristics of the traffic
	// flows generated between the source and destination endpoints.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=1
	FlowProfiles []networkingv1.FlowProfile `json:"flowProfiles"`

	// Options for tracing the generated packets through the dataplane.
	// +kubebuilder:validation:Optional
	TraceOptions *networkingv1.TraceOptions `json:"traceOptions,omitempty"`
}

// ResourceInfo is shared with the zonal API rather than redeclared, so the two
// cannot drift: the validation rules the zonal type carries apply here too.

// Specifies an endpoint for network flows at the global level. It requires
// exactly one of `ip` or `resourceRef` to be defined.
// +kubebuilder:validation:XValidation:rule="has(self.ip) != has(self.resourceRef)",message="must specify either ip or resourceRef, but not both"
// +kubebuilder:validation:XValidation:rule="!has(self.resourceRef) || (has(self.zone) && size(self.zone) > 0)",message="zone is required when resourceRef is set"
type FlowEndpointSelector struct {

	// An IP address denoting a specific network endpoint.
	// For example, `10.0.0.1`.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Format=ipv4
	IP *string `json:"ip,omitempty"`

	// A reference to a Kubernetes resource denoting a specific network endpoint.
	// +kubebuilder:validation:Optional
	ResourceRef *networkingv1.ResourceInfo `json:"resourceRef,omitempty"`

	// The name of the zone of the endpoint. It is required when `resourceRef` is
	// set, because a cluster reference identifies a cluster within a zone. The
	// `FlowGenerator` runs in the zone of a `resourceRef` source. If the source
	// is unset or uses `ip`, the `FlowGenerator` runs in every zone.
	// For example, `zone1`.
	// +kubebuilder:validation:Optional
	Zone string `json:"zone,omitempty"`
}
