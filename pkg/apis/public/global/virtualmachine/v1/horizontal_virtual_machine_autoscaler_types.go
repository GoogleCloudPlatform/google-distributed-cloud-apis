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
	// Condition types for HorizontalVirtualMachineAutoscaler.
	AutoscalerScalingActiveConditionType  = "ScalingActive"
	AutoscalerAbleToScaleConditionType    = "AbleToScale"
	AutoscalerScalingLimitedConditionType = "ScalingLimited"

	// Condition reasons for HorizontalVirtualMachineAutoscaler.
	AutoscalerReasonTargetNotFound         = "TargetNotFound"
	AutoscalerReasonGroupDeleting          = "GroupDeleting"
	AutoscalerReasonDuplicateTarget        = "DuplicateTarget"
	AutoscalerReasonZoneUnreachable        = "ZoneUnreachable"
	AutoscalerReasonInitializing           = "Initializing"
	AutoscalerReasonAutoscalingDisabled    = "AutoscalingDisabled"
	AutoscalerReasonMetricsAvailable       = "MetricsAvailable"
	AutoscalerReasonTargetScaledToZero     = "TargetScaledToZero"
	AutoscalerReasonMetricsUnavailable     = "MetricsUnavailable"
	AutoscalerReasonScalingInactive        = "ScalingInactive"
	AutoscalerReasonReadyToScale           = "ReadyToScale"
	AutoscalerReasonScaleTargetUnavailable = "ScaleTargetUnavailable"
	AutoscalerReasonMaxReplicasReached     = "MaxReplicasReached"
	AutoscalerReasonMinReplicasReached     = "MinReplicasReached"
	AutoscalerReasonPolicyLimited          = "PolicyLimited"
	AutoscalerReasonDesiredWithinRange     = "DesiredWithinRange"
)

// HorizontalVirtualMachineAutoscaler is the user-facing resource used to manage
// autoscaling for ManagedInstanceGroup resources.
// +genclient
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:path=horizontalvirtualmachineautoscalers,singular=horizontalvirtualmachineautoscaler,shortName={hvma,hvmautoscaler}
// +kubebuilder:printcolumn:name="Target",type="string",JSONPath=".spec.targetRef.name"
// +kubebuilder:printcolumn:name="Mode",type="string",JSONPath=".spec.autoscalingPolicy.mode"
// +kubebuilder:printcolumn:name="Min",type="integer",JSONPath=".spec.autoscalingPolicy.minNumReplicas"
// +kubebuilder:printcolumn:name="Max",type="integer",JSONPath=".spec.autoscalingPolicy.maxNumReplicas"
// +kubebuilder:printcolumn:name="Replicas",type="integer",JSONPath=".status.currentReplicas"
// +kubebuilder:printcolumn:name="Desired",type="integer",JSONPath=".status.desiredReplicas"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
// +gdcloud:manifest:relevant=false,oc=vmm
type HorizontalVirtualMachineAutoscaler struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   HorizontalVirtualMachineAutoscalerSpec   `json:"spec,omitempty"`
	Status HorizontalVirtualMachineAutoscalerStatus `json:"status,omitempty"`
}

// HorizontalVirtualMachineAutoscalerSpec defines the desired state of
// HorizontalVirtualMachineAutoscaler.
type HorizontalVirtualMachineAutoscalerSpec struct {
	// TargetRef points to the target ManagedInstanceGroup.
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="targetRef is immutable"
	// +kubebuilder:validation:XValidation:rule="self.kind == 'ManagedInstanceGroup'",message="targetRef.kind must be ManagedInstanceGroup"
	// +kubebuilder:validation:XValidation:rule="has(self.apiGroup) && self.apiGroup == 'virtualmachine.global.gdc.goog'",message="targetRef.apiGroup must be virtualmachine.global.gdc.goog"
	// +kubebuilder:validation:XValidation:rule="self.name != ''",message="targetRef.name must be specified"
	TargetRef corev1.TypedLocalObjectReference `json:"targetRef"`

	// AutoscalingPolicy defines the scaling rules and thresholds for the MIG.
	AutoscalingPolicy VirtualMachineAutoscalingPolicy `json:"autoscalingPolicy"`
}

// AutoscalerMode defines the operating mode for the autoscaler.
// +kubebuilder:validation:Enum=On;Off
type AutoscalerMode string

const (
	// AutoscalerModeOn enables all autoscaler activities according to policy.
	AutoscalerModeOn AutoscalerMode = "On"

	// AutoscalerModeOff disables the autoscaler while maintaining its configuration.
	AutoscalerModeOff AutoscalerMode = "Off"

	// DefaultMinNumReplicas is the default MinNumReplicas for a VirtualMachineAutoscalingPolicy.
	DefaultMinNumReplicas int32 = 1
)

// VirtualMachineAutoscalingPolicy defines the policies for scaling the MIG.
// +kubebuilder:validation:XValidation:rule="!has(self.minNumReplicas) || self.minNumReplicas <= self.maxNumReplicas",message="minNumReplicas must be less than or equal to maxNumReplicas"
type VirtualMachineAutoscalingPolicy struct {
	// Mode defines the operating mode for this policy: On (default) or Off.
	// +optional
	// +kubebuilder:default="On"
	Mode *AutoscalerMode `json:"mode,omitempty"`

	// MinNumReplicas is the minimum number of running instances. Defaults to 1.
	// +optional
	// +kubebuilder:default=1
	// +kubebuilder:validation:Minimum=1
	MinNumReplicas *int32 `json:"minNumReplicas,omitempty"`

	// MaxNumReplicas is the maximum number of running instances.
	// +kubebuilder:validation:Minimum=1
	MaxNumReplicas int32 `json:"maxNumReplicas"`

	// StabilizationPeriod specifies the stabilization windows for scaling in and out.
	// +optional
	StabilizationPeriod *AutoscalerStabilizationPeriod `json:"stabilizationPeriod,omitempty"`

	// Metrics contains the specifications used to calculate the desired replica count.
	// Defaults to CPU resource metric with average utilization of 60%.
	// +optional
	// +kubebuilder:validation:MaxItems=1
	// +listType=atomic
	Metrics []AutoscalerMetricSpec `json:"metrics,omitempty"`
}

const (
	// DefaultStabilizationWindowSeconds is the default scale-in and scale-out stabilization time in seconds.
	DefaultStabilizationWindowSeconds int32 = 300
)

// AutoscalerStabilizationPeriod defines the time windows for scale-in and scale-out stabilizations.
type AutoscalerStabilizationPeriod struct {
	// ScaleInSeconds is the scale-in stabilization time in seconds. Defaults to 300.
	// +optional
	// +kubebuilder:default=300
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=3600
	ScaleInSeconds *int32 `json:"scaleInSeconds,omitempty"`

	// ScaleOutSeconds is the scale-out stabilization time in seconds. Defaults to 300.
	// +optional
	// +kubebuilder:default=300
	// +kubebuilder:validation:Minimum=0
	// +kubebuilder:validation:Maximum=3600
	ScaleOutSeconds *int32 `json:"scaleOutSeconds,omitempty"`
}

// AutoscalerMetricSourceType indicates the type of metric.
// +kubebuilder:validation:Enum=Resource
type AutoscalerMetricSourceType string

const (
	// ResourceMetricSourceType is a resource metric known to Kubernetes.
	ResourceMetricSourceType AutoscalerMetricSourceType = "Resource"
)

// AutoscalerMetricSpec specifies how to scale based on a single metric.
// +kubebuilder:validation:XValidation:rule="self.type != 'Resource' || has(self.resource)",message="resource must be set when type is Resource"
type AutoscalerMetricSpec struct {
	// Type is the type of metric source.
	// Currently only `Resource` metric type is supported.
	Type AutoscalerMetricSourceType `json:"type"`

	// Resource refers to a resource metric known to Kubernetes.
	// +optional
	Resource *AutoscalerResourceMetricSource `json:"resource,omitempty"`
}

// AutoscalerResourceMetricSource indicates how to scale on a resource metric known to Kubernetes.
type AutoscalerResourceMetricSource struct {
	// Name is the name of the resource in question.
	// Currently only `cpu` resource type is supported.
	// +kubebuilder:validation:Enum=cpu
	Name corev1.ResourceName `json:"name"`

	// Target specifies the target value for the given metric.
	Target AutoscalerMetricTarget `json:"target"`
}

// AutoscalerMetricTargetType specifies the type of metric being targeted: "Utilization".
// +kubebuilder:validation:Enum=Utilization
type AutoscalerMetricTargetType string

const (
	// UtilizationMetricType declares a target is an AverageUtilizationPercentage value.
	UtilizationMetricType AutoscalerMetricTargetType = "Utilization"

	// DefaultCPUUtilizationPercentage is the default target CPU average utilization percentage.
	DefaultCPUUtilizationPercentage int32 = 60
)

// AutoscalerMetricTarget defines the target average utilization of a specific metric.
// +kubebuilder:validation:XValidation:rule="self.type != 'Utilization' || has(self.averageUtilizationPercentage)",message="averageUtilizationPercentage must be set when type is Utilization"
type AutoscalerMetricTarget struct {
	// Type represents the metric type.
	// Currently only `Utilization` metric type is supported.
	Type AutoscalerMetricTargetType `json:"type"`

	// AverageUtilizationPercentage is the target value of the average of the
	// resource metric across all relevant instances, represented as a
	// percentage of the requested value of the resource for the instances.
	// +optional
	// +kubebuilder:validation:Minimum=1
	// +kubebuilder:validation:Maximum=100
	AverageUtilizationPercentage *int32 `json:"averageUtilizationPercentage,omitempty"`
}

// HorizontalVirtualMachineAutoscalerStatus defines the observed state of
// HorizontalVirtualMachineAutoscaler.
type HorizontalVirtualMachineAutoscalerStatus struct {
	// ErrorStatus contains a detailed log of errors encountered during reconciliation.
	// +optional
	ErrorStatus *corev1alpha1.ErrorStatus `json:"errorStatus,omitempty"`

	// Conditions represents the observations of this autoscaler's current state.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// ObservedGeneration is the most recent generation observed by the controller.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// CurrentReplicas is current number of active VM instances reconciled by the target group.
	// +optional
	CurrentReplicas int32 `json:"currentReplicas,omitempty"`

	// DesiredReplicas is desired number of VM instances calculated by the scaling engine.
	// +optional
	DesiredReplicas int32 `json:"desiredReplicas,omitempty"`

	// CurrentMetrics is the last read state of the metrics used by this autoscaler.
	// +optional
	// +kubebuilder:validation:MaxItems=1
	// +listType=atomic
	CurrentMetrics []AutoscalerMetricStatus `json:"currentMetrics,omitempty"`

	// LastScaleTime is the timestamp of the last scale actuation event.
	// +optional
	LastScaleTime *metav1.Time `json:"lastScaleTime,omitempty"`
}

// AutoscalerMetricStatus describes the last-read state of a single metric.
type AutoscalerMetricStatus struct {
	// Type is the type of metric source.
	// Currently only `Resource` metric type is supported.
	Type AutoscalerMetricSourceType `json:"type"`

	// Resource refers to a resource metric known to Kubernetes.
	// +optional
	Resource *AutoscalerResourceMetricStatus `json:"resource,omitempty"`
}

// AutoscalerResourceMetricStatus indicates the current value of a resource metric known to Kubernetes.
type AutoscalerResourceMetricStatus struct {
	// Name is the name of the resource in question.
	Name corev1.ResourceName `json:"name"`

	// Current contains the current value for the given metric.
	Current AutoscalerMetricValueStatus `json:"current"`
}

// AutoscalerMetricValueStatus holds the current value for a metric.
type AutoscalerMetricValueStatus struct {
	// AverageUtilizationPercentage is the current value of the average of the
	// resource metric across all relevant instances, represented as a
	// percentage of the requested value of the resource for the instances.
	// +optional
	AverageUtilizationPercentage *int32 `json:"averageUtilizationPercentage,omitempty"`
}

// +kubebuilder:object:root=true

// HorizontalVirtualMachineAutoscalerList contains a list of HorizontalVirtualMachineAutoscaler.
type HorizontalVirtualMachineAutoscalerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []HorizontalVirtualMachineAutoscaler `json:"items"`
}

func init() {
	SchemeBuilder.Register(
		&HorizontalVirtualMachineAutoscaler{},
		&HorizontalVirtualMachineAutoscalerList{},
	)
}
