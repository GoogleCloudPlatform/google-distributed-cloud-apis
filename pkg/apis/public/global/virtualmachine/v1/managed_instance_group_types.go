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

const (
	// ManagedInstanceGroupReadyConditionType is the condition type that indicates
	// that the ManagedInstanceGroup is ready for use.
	ManagedInstanceGroupReadyConditionType = "Ready"

	// ManagedInstanceGroupUpToDateConditionType is the condition type that indicates
	// that the ManagedInstanceGroup is up to date with the latest template.
	ManagedInstanceGroupUpToDateConditionType = "UpToDate"

	// ManagedInstanceGroupScalingConditionType is the condition type that indicates
	// that the ManagedInstanceGroup is scaling.
	ManagedInstanceGroupScalingConditionType = "Scaling"

	// Ready condition reasons.
	MIGReasonMinimumReplicasAvailable   = "MinimumReplicasAvailable"
	MIGReasonMinimumReplicasUnavailable = "MinimumReplicasUnavailable"

	// Scaling condition reasons.
	MIGReasonScalingUp   = "ScalingUp"
	MIGReasonScalingDown = "ScalingDown"
	MIGReasonAsRequested = "AsRequested"

	// UpToDate condition reasons.
	MIGReasonTemplateInSync   = "TemplateInSync"
	MIGReasonTemplateOutdated = "TemplateOutdated"

	// All condition reasons.
	MIGReasonTemplateNotFound      = "TemplateNotFound"
	MIGReasonGroupDeleting         = "GroupDeleting"
	MIGReasonTargetZoneUnreachable = "TargetZoneUnreachable"
)

// +genclient
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:subresource:scale:specpath=.spec.targetSize,statuspath=.status.replicas,selectorpath=.status.instanceSelector
// +kubebuilder:resource:path=managedinstancegroups,singular=managedinstancegroup,shortName={mig,migs}
// +kubebuilder:printcolumn:name="Target Size",type="integer",JSONPath=".spec.targetSize"
// +kubebuilder:printcolumn:name="Replicas",type="integer",JSONPath=".status.replicas"
// +kubebuilder:printcolumn:name="Ready Replicas",type="integer",JSONPath=".status.readyReplicas"
// +kubebuilder:printcolumn:name="Updated Replicas",type="integer",JSONPath=".status.updatedReplicas"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:validation:XValidation:rule="(has(self.spec) && has(self.spec.baseInstanceName)) || size(self.metadata.name) <= 47",message="metadata.name must be 47 characters or less when spec.baseInstanceName is omitted"
// +kubebuilder:validation:XValidation:rule="(has(self.spec) && has(self.spec.baseInstanceName)) || self.metadata.name.matches('^[a-z]([-a-z0-9]*[a-z0-9])?$')",message="metadata.name must comply with RFC 1035 format when spec.baseInstanceName is omitted"
// +gdcloud:manifest:relevant=true,oc=vmm,component=compute,multigroup=true
// +gdcloud:manifest:entities="instance-groups",verbs=describe;list;list-instances
// +gdcloud:manifest:rbac="describe,list,list-instances:project-vm-admin"
// +gdcloud:manifest:component=compute/instance-groups,entities="managed",verbs=create;delete;describe;describe-instance;list;list-errors;list-instances;recreate-instances;set-instance-template;update
// +gdcloud:manifest:rbac="create,delete,describe,describe-instance,list,list-errors,list-instances,recreate-instances,set-instance-template,update:project-vm-admin"
// ManagedInstanceGroup represents the configuration and state of a Managed Instance Group.
type ManagedInstanceGroup struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ManagedInstanceGroupSpec   `json:"spec,omitempty"`
	Status ManagedInstanceGroupStatus `json:"status,omitempty"`
}

// ManagedInstanceGroupSpec defines the desired state of ManagedInstanceGroup.
// +kubebuilder:validation:XValidation:rule="has(self.baseInstanceName) == has(oldSelf.baseInstanceName) && (!has(self.baseInstanceName) || self.baseInstanceName == oldSelf.baseInstanceName)",message="baseInstanceName is immutable"
type ManagedInstanceGroupSpec struct {
	// BaseInstanceName specifies the base name (prefix) attached to all instances in this group.
	// Must comply with RFC 1035 format (lowercase alphanumeric characters or hyphens, starting with a letter and ending with a letter or digit)
	// and cannot exceed 47 characters to leave room for generated instance name suffixes.
	// If omitted, metadata.name is used as the base name and must meet the same requirements.
	// +optional
	// +kubebuilder:validation:MaxLength=47
	// +kubebuilder:validation:Pattern=`^[a-z]([-a-z0-9]*[a-z0-9])?$`
	BaseInstanceName string `json:"baseInstanceName,omitempty"`

	// DistributionPolicy specifies the intended distribution of managed instances across target zones.
	// Currently, only single-zone managed instance groups are supported.
	DistributionPolicy *DistributionPolicy `json:"distributionPolicy"`

	// The update policy for this managed instance group.
	// Controls how outdated instances are replaced when the MIG is updated.
	// +optional
	UpdatePolicy *UpdatePolicy `json:"updatePolicy,omitempty"`

	// AutoHealingPolicies defines the autohealing policies for instances in this group.
	// Currently, at most one autohealing policy is supported per MIG.
	// +optional
	// +kubebuilder:validation:MaxItems=1
	// +kubebuilder:validation:XValidation:rule="size(self) <= 1",message="at most one autoHealingPolicy is supported"
	// +listType=atomic
	AutoHealingPolicies []AutoHealingPolicy `json:"autoHealingPolicies,omitempty"`

	// InstanceTemplate references the instance template object used for creating new instances in the group.
	// +kubebuilder:validation:XValidation:rule="has(self.name) && size(self.name) > 0",message="instanceTemplate.name must be specified"
	InstanceTemplate corev1.LocalObjectReference `json:"instanceTemplate"`

	// TargetSize is the target number of running instances managed by this group.
	// Must be a non-negative integer (greater than or equal to 0).
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:default=1
	// +optional
	TargetSize *int32 `json:"targetSize,omitempty"`
}

const (
	// DefaultMIGTargetSize is the default TargetSize for a ManagedInstanceGroup.
	DefaultMIGTargetSize int32 = 1
)

// DistributionPolicy specifies distribution details across target zones.
type DistributionPolicy struct {
	// Zones is the list of target zones where managed instance groups will be created.
	// Currently, only single-zone deployment is supported; exactly one zone must be specified.
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=1
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="distributionPolicy.zones is immutable"
	Zones []TargetZone `json:"zones"`
}

// TargetZone specifies a single target zone for managed instance group placement.
type TargetZone struct {
	// Zone is the name of the target zone (e.g., "us-central1-a").
	// +kubebuilder:validation:XValidation:rule="size(self) > 0",message="zone must be specified"
	Zone string `json:"zone"`
}

// UpdatePolicy defines the rollout configuration for replacing outdated VMs.
type UpdatePolicy struct {
	// MaxUnavailable controls the maximum number of VMs that can be deleted
	// simultaneously during a rolling update. Must be at least 1. Defaults to 1.
	// +optional
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	MaxUnavailable *int32 `json:"maxUnavailable,omitempty"`
}

// AutoHealingPolicy defines an autohealing policy for a ManagedInstanceGroup.
// +kubebuilder:validation:XValidation:rule="has(self.healthCheck)",message="healthCheck must be specified"
type AutoHealingPolicy struct {
	// HealthCheck configures health check-based autohealing for instances in this group.
	// +optional
	HealthCheck *HealthCheckPolicy `json:"healthCheck,omitempty"`
}

// HealthCheckPolicy configures health check-based autohealing for a ManagedInstanceGroup.
type HealthCheckPolicy struct {
	// InitialDelaySeconds is the number of seconds a new VM is allowed to initialize and run its startup script after entering the Running state.
	// During this window, unhealthy probe signals are ignored to prevent premature recreation.
	// The value must be between 0 and 3600 seconds (default: 300).
	// +optional
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=3600
	// +kubebuilder:default=300
	InitialDelaySeconds *int32 `json:"initialDelaySeconds,omitempty"`

	// Spec defines the desired mutable health check specification (protocol, port, path, intervals, and thresholds).
	// +required
	Spec HealthCheckSpec `json:"spec"`
}

// HealthCheckSpec describes the attributes of a health check probe.
// +kubebuilder:validation:XValidation:rule="(has(self.timeoutSec) ? self.timeoutSec : 5) <= (has(self.checkIntervalSec) ? self.checkIntervalSec : 5)",message="timeoutSec must be less than or equal to checkIntervalSec"
type HealthCheckSpec struct {
	// ProbeHandler defines the parameters for health check probes.
	// +kubebuilder:validation:XValidation:rule="(has(self.tcpHealthCheck) ? 1 : 0) + (has(self.httpHealthCheck) ? 1 : 0) + (has(self.httpsHealthCheck) ? 1 : 0) == 1",message="Exactly one probe type must be specified."
	ProbeHandler `json:",inline"`

	// CheckIntervalSec is the amount of time in seconds from the start of one probe to the start of the next one.
	// Must be between 1 and 300 seconds (default: 5).
	// +optional
	// +kubebuilder:default=5
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=300
	CheckIntervalSec *int32 `json:"checkIntervalSec,omitempty"`

	// TimeoutSec is the time in seconds to wait before claiming failure.
	// Must be between 1 and 300 seconds and less than or equal to checkIntervalSec (default: 5).
	// +optional
	// +kubebuilder:default=5
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=300
	TimeoutSec *int32 `json:"timeoutSec,omitempty"`

	// HealthyThreshold is the number of sequential probes that must succeed for the endpoint to be considered healthy.
	// Must be between 1 and 10 (default: 2).
	// +optional
	// +kubebuilder:default=2
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=10
	HealthyThreshold *int32 `json:"healthyThreshold,omitempty"`

	// UnhealthyThreshold is the number of sequential probes that must fail for the endpoint to be considered unhealthy.
	// Must be between 1 and 10 (default: 2).
	// +optional
	// +kubebuilder:default=2
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=10
	UnhealthyThreshold *int32 `json:"unhealthyThreshold,omitempty"`
}

// ProbeHandler defines the available probes for a health check.
// One and only one of the fields must be specified.
type ProbeHandler struct {
	// TCPHealthCheck defines probes using a TCP port.
	// +optional
	TCPHealthCheck *TCPHealthCheck `json:"tcpHealthCheck,omitempty"`

	// HTTPHealthCheck defines probes using an HTTP port.
	// +optional
	HTTPHealthCheck *HTTPHealthCheck `json:"httpHealthCheck,omitempty"`

	// HTTPSHealthCheck defines probes using an HTTPS port.
	// +optional
	HTTPSHealthCheck *HTTPSHealthCheck `json:"httpsHealthCheck,omitempty"`
}

// TCPHealthCheck specifies parameters for TCP health check probes.
type TCPHealthCheck struct {
	// Port is the port number on which the health check will be performed.
	// +optional
	// +kubebuilder:default=80
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	Port *int32 `json:"port,omitempty"`
}

// HTTPHealthCheck specifies parameters for HTTP health check probes.
type HTTPHealthCheck struct {
	// Port is the port number on which the health check will be performed.
	// +optional
	// +kubebuilder:default=80
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	Port *int32 `json:"port,omitempty"`

	// Host is the value of the host header in the HTTP health check request.
	// If left empty, the host header is set to the destination IP address.
	// Must be at most 2048 bytes and contain only printable non-whitespace ASCII characters without '/', '?', '#', or '@'.
	// +optional
	// +kubebuilder:validation:MaxLength=2048
	// +kubebuilder:validation:Pattern="^[!-~]*$"
	// +kubebuilder:validation:XValidation:rule="!self.contains('/') && !self.contains('?') && !self.contains('#') && !self.contains('@')",message="host must not contain '/', '?', '#', or '@'"
	Host string `json:"host,omitempty"`

	// RequestPath is the request path of the HTTP health check request.
	// Must start with '/' and contain only printable non-whitespace ASCII characters (at most 2048 bytes).
	// +optional
	// +kubebuilder:default="/"
	// +kubebuilder:validation:MaxLength=2048
	// +kubebuilder:validation:Pattern="^/[!-~]*$"
	RequestPath string `json:"requestPath,omitempty"`

	// Response creates a content-based HTTP health check when specified.
	// Must be at most 1024 UTF-8 bytes.
	// +optional
	// +kubebuilder:validation:MaxLength=1024
	// +kubebuilder:validation:XValidation:rule="size(bytes(self)) <= 1024",message="response must be at most 1024 bytes"
	Response string `json:"response,omitempty"`
}

// HTTPSHealthCheck specifies parameters for HTTPS health check probes.
type HTTPSHealthCheck struct {
	// Port is the port number on which the health check will be performed.
	// +optional
	// +kubebuilder:default=443
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=65535
	Port *int32 `json:"port,omitempty"`

	// Host is the value of the host header in the HTTPS health check request.
	// If left empty, the host header is set to the destination IP address.
	// Must be at most 2048 bytes and contain only printable non-whitespace ASCII characters without '/', '?', '#', or '@'.
	// +optional
	// +kubebuilder:validation:MaxLength=2048
	// +kubebuilder:validation:Pattern="^[!-~]*$"
	// +kubebuilder:validation:XValidation:rule="!self.contains('/') && !self.contains('?') && !self.contains('#') && !self.contains('@')",message="host must not contain '/', '?', '#', or '@'"
	Host string `json:"host,omitempty"`

	// RequestPath is the request path of the HTTPS health check request.
	// Must start with '/' and contain only printable non-whitespace ASCII characters (at most 2048 bytes).
	// +optional
	// +kubebuilder:default="/"
	// +kubebuilder:validation:MaxLength=2048
	// +kubebuilder:validation:Pattern="^/[!-~]*$"
	RequestPath string `json:"requestPath,omitempty"`

	// Response creates a content-based HTTPS health check when specified.
	// Must be at most 1024 UTF-8 bytes.
	// +optional
	// +kubebuilder:validation:MaxLength=1024
	// +kubebuilder:validation:XValidation:rule="size(bytes(self)) <= 1024",message="response must be at most 1024 bytes"
	Response string `json:"response,omitempty"`
}

// ManagedInstanceGroupStatus defines the observed state of ManagedInstanceGroup.
type ManagedInstanceGroupStatus struct {
	// ErrorStatus contains a detailed log of errors encountered during reconciliation.
	// +optional
	ErrorStatus *corev1alpha1.ErrorStatus `json:"errorStatus,omitempty"`

	// Conditions represents the observations of this Managed Instance Group's overall state.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// ObservedGeneration is the most recent generation observed by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// InstanceSelector is the label query over VM instances matching the MIG.
	// +optional
	InstanceSelector string `json:"instanceSelector,omitempty"`

	// Replicas is the total number of active, non-deleting VM instances managed by this group.
	// +optional
	Replicas int32 `json:"replicas,omitempty"`

	// ReadyReplicas tracks the total number of available (running and healthy) VM instances managed by this group.
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`

	// UpdatedReplicas tracks the total number of VM instances currently running the latest InstanceTemplate.
	// +optional
	UpdatedReplicas int32 `json:"updatedReplicas,omitempty"`

	// Zones is an itemized list showing the health of each targeted zone.
	// +listType=map
	// +listMapKey=name
	// +optional
	Zones []ManagedInstanceGroupZoneStatus `json:"zones,omitempty"`
}

// ManagedInstanceGroupZoneStatus represents the health of a targeted zone.
type ManagedInstanceGroupZoneStatus struct {
	// Name is the name of the zone (e.g., "us-central1-a").
	Name string `json:"name"`

	// Status is the raw status copied from the zonal object.
	// +optional
	Status ZonalManagedInstanceGroupStatus `json:"status,omitempty"`
}

// ZonalManagedInstanceGroupStatus tracks the real-time execution of the fleet within a specific zone.
type ZonalManagedInstanceGroupStatus struct {
	// ErrorStatus contains a detailed log of errors encountered during reconciliation.
	// +optional
	ErrorStatus *corev1alpha1.ErrorStatus `json:"errorStatus,omitempty"`

	// Conditions represents the observations of this Managed Instance Group's overall state.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// ObservedGeneration is the most recent generation observed by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Replicas is the total number of active, non-deleting VM instances managed by this group.
	// +optional
	Replicas int32 `json:"replicas,omitempty"`

	// InstanceSelector is the label query over VM instances matching the MIG.
	// +optional
	InstanceSelector string `json:"instanceSelector,omitempty"`

	// UpdatedReplicas tracks the total number of instances in the group that are currently running the latest version of the InstanceTemplate.
	// +optional
	UpdatedReplicas int32 `json:"updatedReplicas,omitempty"`

	// ReadyReplicas tracks the total number of available (running and healthy) VM instances managed by this group.
	// +optional
	ReadyReplicas int32 `json:"readyReplicas,omitempty"`
}

// +kubebuilder:object:root=true

// ManagedInstanceGroupList contains a list of ManagedInstanceGroup.
type ManagedInstanceGroupList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ManagedInstanceGroup `json:"items"`
}

func init() {
	SchemeBuilder.Register(
		&ManagedInstanceGroup{},
		&ManagedInstanceGroupList{},
	)
}
