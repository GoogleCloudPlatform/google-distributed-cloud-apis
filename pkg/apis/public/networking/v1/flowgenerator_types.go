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
	corev1alpha1 "github.com/googlecloudplatform/google-distributed-cloud-apis/pkg/apis/core/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// The name is also the value of the networking.private.gdc.goog/flowgenerator
// label on the CiliumFlowGens generated for this FlowGenerator, so it must fit
// a label value.
// +kubebuilder:validation:XValidation:rule="size(self.metadata.name) <= 63",message="FlowGenerator name must be no more than 63 characters"

// +genclient
// +genclient:nonNamespaced
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Cluster
// +kubebuilder:printcolumn:name="Trace ID",type="integer",JSONPath=".status.traces[0].traceID",description="The trace ID of the first trace; status.traces lists the trace IDs of all traces."
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
// +k8s:deepcopy-gen:interfaces=k8s.io/apimachinery/pkg/runtime.Object
// +gdcloud:manifest:relevant=false,oc=unet
// Defines the schema for the `FlowGenerator` API.
type FlowGenerator struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// The desired configuration for the `FlowGenerator` resource.
	Spec FlowGeneratorSpec `json:"spec,omitempty"`

	// The observed state of the `FlowGenerator` resource.
	Status FlowGeneratorStatus `json:"status,omitempty"`
}

// Defines the configuration of a `FlowGenerator` resource.
//
// Rule 1: Immutability (from previous step).
// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="FlowGenerator specification is immutable and cannot be changed after creation."
//
// Rule 2: If Source is empty or is an IP, Destination must be an IP (cannot be a Resource).
// +kubebuilder:validation:XValidation:rule="(has(self.sourceEndpoint) && has(self.sourceEndpoint.resourceRef)) || !has(self.destinationEndpoint.resourceRef)",message="If sourceEndpoint is empty or is an IP, destinationEndpoint.resourceRef cannot be set (destination must be an IP)."
type FlowGeneratorSpec struct {
	// The source endpoint from where the network flows are generated.
	// +kubebuilder:validation:Optional
	SourceEndpoint *FlowEndpointSelector `json:"sourceEndpoint,omitempty"` // A pointer: a zero struct would be written as {} and fail the endpoint rule.

	// The destination endpoint that receives the generated network flows.
	// +kubebuilder:validation:Required
	DestinationEndpoint FlowEndpointSelector `json:"destinationEndpoint"`

	// The configuration profile defining the characteristics of the traffic flows generated between the source and destination endpoints.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=1
	FlowProfiles []FlowProfile `json:"flowProfiles"`

	// Options for tracing the generated packets through the dataplane.
	// +optional
	TraceOptions *TraceOptions `json:"traceOptions,omitempty"`
}

// Configures how the dataplane traces the generated packets.
type TraceOptions struct {
	// Whether the dataplane reports verbose debug events for the generated
	// packets, such as connection tracking lookups, NAT translations and FIB
	// lookups, in addition to the entry and exit trace points, policy verdicts
	// and drops it always reports. Defaults to `false`.
	// +kubebuilder:default=false
	// +optional
	DataplaneDebug bool `json:"dataplaneDebug,omitempty"`
}

// Specifies an endpoint for network flows.
// It requires exactly one of `ip` or `resourceRef` to be defined.
// +kubebuilder:validation:XValidation:rule="has(self.ip) != has(self.resourceRef)",message="must specify either ip or resourceRef, but not both"
type FlowEndpointSelector struct {

	// An IP address denoting a specific network endpoint.
	// For example, `10.0.0.1`.
	// +kubebuilder:validation:Optional
	// +kubebuilder:validation:Format=ipv4
	IP *string `json:"ip,omitempty"`

	// A reference to a Kubernetes resource denoting a specific network endpoint.
	// +kubebuilder:validation:Optional
	ResourceRef *ResourceInfo `json:"resourceRef,omitempty"`
}

// Provides detailed information about a specific Kubernetes resource.
//
// NOTE: two easy-to-miss traps apply to the CEL rules below.
//  1. `namespace` is a CEL RESERVED keyword, so the Kubernetes CEL type
//     checker exposes that property under its escaped name `__namespace__`.
//     Referring to it as `self.objectRef.namespace` fails CRD validation with
//     "undefined field 'namespace'". See k8s.io/apiserver/pkg/cel.Escape.
//  2. Do not compare against an empty single-quoted string. gofmt's doc
//     comment formatter rewrites a doubled apostrophe into a U+201D smart
//     quote, which silently produces an invalid CEL rule. Use size(...)
//     instead, as below.
//
// +kubebuilder:validation:XValidation:rule="self.objectRef.kind in ['Pod', 'VirtualMachine', 'Node']", message="Kind must be one of: ['Pod', 'VirtualMachine', 'Node']"
// +kubebuilder:validation:XValidation:rule="self.objectRef.kind == 'Node' || (has(self.objectRef.__namespace__) && size(self.objectRef.__namespace__) > 0)", message="Namespace is required for Pod and VirtualMachine resources"
// +kubebuilder:validation:XValidation:rule="has(self.objectRef.name) && size(self.objectRef.name) > 0", message="Name is required in the object reference"
// +kubebuilder:validation:XValidation:rule="has(self.clusterRef) && has(self.clusterRef.name) && size(self.clusterRef.name) > 0", message="Name is required in the cluster reference"
// +kubebuilder:validation:XValidation:rule="has(self.clusterRef) && has(self.clusterRef.__namespace__) && size(self.clusterRef.__namespace__) > 0", message="Namespace is required in the cluster reference"
type ResourceInfo struct {
	// The reference identifying a specific Kubernetes object, such as a `Pod`, `VirtualMachine`, or `Node`.
	// +kubebuilder:validation:Required
	ObjectRef corev1.TypedObjectReference `json:"objectRef"`

	// The cluster where the resource is located. For the org infrastructure
	// cluster, use `{namespace: <org>, name: <org>-admin}`. A `VirtualMachine`
	// must use the org infrastructure cluster.
	// +kubebuilder:validation:Required
	ClusterRef corev1alpha1.NamespacedName `json:"clusterRef"`
}

// Defines the network protocol for the flow.
// +kubebuilder:validation:Enum=TCP;UDP
type Protocol string

const (
	// Defines the TCP protocol.
	ProtocolTCP Protocol = "TCP"

	// Defines the UDP protocol.
	ProtocolUDP Protocol = "UDP"
)

// Defines the characteristics of the network flow.
type FlowProfile struct {
	// The protocol and protocol-specific settings for the network flow.
	// +kubebuilder:validation:Required
	ProtocolConfig ProtocolConfiguration `json:"protocolConfig"`

	// The general flow properties, such as total duration, interval between flows, and total flow count.
	// If empty, default values are applied.
	// +optional
	FlowConfig *FlowConfiguration `json:"flowConfig,omitempty"`
}

// Specifies the protocol and protocol-specific settings for the flow.
// Only one protocol (`tcp` or `udp`) can be configured at a time.
// +kubebuilder:validation:XValidation:rule="(has(self.tcp) ? 1 : 0) + (has(self.udp) ? 1 : 0) == 1",message="Exactly one protocol configuration (tcp or udp) must be specified."
type ProtocolConfiguration struct {
	// The configuration parameters for TCP traffic flows.
	// +optional
	TCP *TCPConfiguration `json:"tcp,omitempty"`

	// The configuration parameters for UDP traffic flows.
	// +optional
	UDP *UDPConfiguration `json:"udp,omitempty"`
}

// Defines the configuration for TCP traffic flows.
type TCPConfiguration struct {
	// The source port number for TCP flow generation.
	// The value must be between 1 and 65535, inclusive.
	// For example, `12345`.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	// +optional
	SourcePort *uint16 `json:"sourcePort,omitempty"`

	// The destination port number for receiving TCP flows.
	// The value must be between 1 and 65535, inclusive.
	// If empty, it defaults to 80.
	// For example, `80`.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	// +optional
	DestinationPort *uint16 `json:"destinationPort,omitempty"`
}

// Defines the configuration for UDP traffic flows.
type UDPConfiguration struct {
	// The source port number for UDP flow generation.
	// The value must be between 1 and 65535, inclusive.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	// +optional
	SourcePort *uint16 `json:"sourcePort,omitempty"`

	// The destination port number for receiving UDP flows.
	// The value must be between 1 and 65535, inclusive.
	// If empty, it defaults to 53.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	// +optional
	DestinationPort *uint16 `json:"destinationPort,omitempty"`
}

// Holds general parameters for generating network flows.
// +kubebuilder:validation:XValidation:rule="!(has(self.durationSeconds) && has(self.flowCount))", message="durationSeconds and flowCount are mutually exclusive; only one can be specified."
type FlowConfiguration struct {
	// The interval between two subsequent flows being generated, in seconds.
	// The value must be between 0 and 10, inclusive.
	// A value of 0, the default, means an interval of 500 milliseconds.
	// For example, `5`.
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=10
	// +optional
	IntervalSeconds *uint32 `json:"intervalSeconds,omitempty"`

	// The duration, in seconds, for which flows should be generated.
	// This field cannot be specified if `flowCount` is specified.
	// Since only one of `durationSeconds` and `flowCount` can be specified, if both are unset, flows are generated for 60 seconds (1 minute).
	// For example, `60`.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=3600
	// +optional
	DurationSeconds *uint32 `json:"durationSeconds,omitempty"`

	// The number of sequential flows to be initiated by the generator.
	// This field cannot be specified if `durationSeconds` is specified.
	// For example, `10`.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=50
	// +optional
	FlowCount *uint32 `json:"flowCount,omitempty"`
}

// Defines the observed state of a `FlowGenerator` resource.
type FlowGeneratorStatus struct {
	// The list of traces generated for this `FlowGenerator` resource, each with
	// the trace ID its packets carry and the source port it uses. A
	// destination with no gateway gets one trace, and an external load
	// balancer destination gets one trace per perimeter gateway.
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=16
	// +optional
	Traces []FlowGeneratorTraceStatus `json:"traces,omitempty"`

	// The latest available observations of the current state of the
	// `FlowGenerator` resource, rolled up across its traces: when traces
	// disagree, the conditions report the most severe reason.
	// Known condition types are:
	// * `Ready`: Indicates whether the request has been accepted and the underlying
	//   flow-tracing resources have been successfully programmed. While it is `False`,
	//   its reason says what flow generation is waiting for or why it cannot run.
	// * `Progressing`: Indicates whether flows are currently being generated. This condition
	//   is transient and may flip to `False` while a source workload is rescheduled.
	// * `Complete`: Indicates that flow generation has permanently finished, either because
	//   the configured limits were reached, because it terminated with an error, or
	//   because the configuration can never run. In the last two cases, `Ready` is
	//   `False` with the same reason.
	//   This condition is monotonic: once `True` it is never set back to `False`.
	// +optional
	// +patchMergeKey=type
	// +patchStrategy=merge
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty" patchStrategy:"merge" patchMergeKey:"type"`
}

// Defines the lifecycle state of one trace of a `FlowGenerator` resource.
// +kubebuilder:validation:Enum=Pending;Generating;LimitsReached;Failed;SourceRescheduled
type FlowGeneratorTraceState string

const (
	// Indicates that the trace has not started generating flows yet, or has
	// paused, for example while its source is rescheduled. The reason says
	// what it is waiting for.
	FlowGeneratorTracePending FlowGeneratorTraceState = "Pending"

	// Indicates that the trace is generating flows.
	FlowGeneratorTraceGenerating FlowGeneratorTraceState = "Generating"

	// Indicates that the trace reached its configured duration or flow count.
	FlowGeneratorTraceLimitsReached FlowGeneratorTraceState = "LimitsReached"

	// Indicates that the trace stopped with an error, or that the dataplane
	// rejected it and it can never run.
	FlowGeneratorTraceFailed FlowGeneratorTraceState = "Failed"

	// Indicates that the source of the trace lost its node and was not placed
	// on another one in time, so the trace stopped.
	FlowGeneratorTraceSourceRescheduled FlowGeneratorTraceState = "SourceRescheduled"
)

// Represents the observed state of one generated trace.
type FlowGeneratorTraceStatus struct {
	// The name of the trace: the FlowGenerator's name and the first 8
	// characters of its UID, followed by `-gw<N>` for the trace of one gateway
	// of a load balancer. For example, `my-fg-1a2b3c4d-gw0`.
	Name string `json:"name"`

	// The trace ID carried in the IPv4 option of the trace's packets. Each
	// trace has a trace ID of its own. A value of 0 is never used. The IPv4
	// option carries the trace ID in 16 bits, so the value is at most 65535.
	// For example, `4097`.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	TraceID *uint32 `json:"traceID"`

	// The source port of the trace's packets. It is the source port of the
	// flow profile if one is set, which every trace of the `FlowGenerator`
	// resource then shares: the traces of the gateways of a load balancer
	// then have the same 5-tuple and differ only in their trace ID.
	// Otherwise, each trace is given an ephemeral port of its own.
	// For example, `49152`.
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	// +optional
	SourcePort *uint16 `json:"sourcePort,omitempty"`

	// The IP address of the perimeter gateway the trace is generated for. It is
	// set only when the destination is the VIP of an external load balancer.
	// For example, `10.200.0.231`.
	// +optional
	GatewayIP string `json:"gatewayIP,omitempty"`

	// The lifecycle state of the trace: `Pending`, `Generating`,
	// `LimitsReached`, `Failed` or `SourceRescheduled`. The last three are
	// final.
	// +optional
	State FlowGeneratorTraceState `json:"state,omitempty"`

	// A CamelCase reason for the state of the trace, such as
	// `PendingResolution`, `Generating`, `TraceIDConflict` or `LimitsReached`.
	// The reasons are the ones the `Ready` condition reports.
	// +optional
	Reason string `json:"reason,omitempty"`

	// A human-readable message about the state of the trace. Once the trace
	// has concluded, it is the message the dataplane concluded it with. When
	// the configured duration or flow count was reached, it reports how many of
	// the flows got a reply. For example,
	// `Reached max flow count or duration limit: 5/5 flows got a reply`.
	// +optional
	Message string `json:"message,omitempty"`
}

// +gdcloud:manifest:relevant=false,oc=unet
// +kubebuilder:object:root=true
// Defines a list of `FlowGenerator` resources.
type FlowGeneratorList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	// A list of `FlowGenerator` resources.
	Items []FlowGenerator `json:"items"`
}

func init() {
	SchemeBuilder.Register(&FlowGenerator{}, &FlowGeneratorList{})
}
