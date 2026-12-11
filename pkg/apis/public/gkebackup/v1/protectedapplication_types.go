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

// Defines relevant resources that belong to a `ProtectedApplication`,
// and how the given application must be backed up or restored.
type ProtectedApplicationSpec struct {
	// The resources that belong to this `ProtectedApplication`.
	ResourceSelection ResourceSelection `json:"resourceSelection"`

	// The components of this protected application.
	// +optional
	Components []Component `json:"components,omitempty"`
}

// The types of selection.
// +kubebuilder:validation:Enum=ApplicationName;Selector
type ResourceSelectionType string

// The supported selection set.
const (
	ResourceSelectionTypeApplicationName ResourceSelectionType = "ApplicationName"
	ResourceSelectionTypeSelector        ResourceSelectionType = "Selector"
)

// Defines how to identify the resources belonging to this application.
type ResourceSelection struct {
	// The type of application source. The `Type` field must be `ApplicationName` or `Selector`.
	// This is the union discriminator.
	// +unionDiscriminator
	Type ResourceSelectionType `json:"type"`

	// The name of a sig-apps application within the same namespace.
	// This is the application the data protection specification applies to.
	// +optional
	ApplicationName *string `json:"applicationName,omitempty"`

	// The resources in the same namespace as the `ProtectedApplication` resource
	// that are selected. The data protection specification is applied to these resources.
	// +optional
	Selector *metav1.LabelSelector `json:"selector,omitempty"`
}

// Defines the kind of the resource.
// +kubebuilder:validation:Enum=Deployment;StatefulSet;Pod
type ResourceKind string

// The supported `ResourceKind` options.
const (
	ResourceKindDeployment  ResourceKind = "Deployment"
	ResourceKindStatefulSet ResourceKind = "StatefulSet"
	ResourceKindPod         ResourceKind = "Pod"
)

// Defines a subset of application resources and their backup and
// restore strategies. An individual component is represented either by
// a list of `StatefulSet` or `Deployment` resources.
type Component struct {
	// The unique name of this component.
	Name string `json:"name"`

	// The kind of resources included in this component.
	// The resource kind can only be `Deployment` or `StatefulSet` or `Pod`.
	// The `Pod` resource kind only supports the `BackupAllRestoreAll` strategy at this time.
	ResourceKind ResourceKind `json:"resourceKind"`

	// The names of resources which belong to this component.
	// It must be a list of names of `Deployment`, `StatefulSet`, or `Pod` resources
	// based on what is defined in the `resourceKind` field.
	ResourceNames []string `json:"resourceNames"`

	// The details of how to back up and restore this component.
	Strategy Strategy `json:"strategy"`
}

// Defines the backup and restore strategies of a component.
// +kubebuilder:validation:Enum=BackupAllRestoreAll;BackupOneRestoreAll;DumpAndLoad
type StrategyType string

// The supported backup and restore strategies.
const (
	StrategyTypeBackupAllRestoreAll StrategyType = "BackupAllRestoreAll"
	StrategyTypeBackupOneRestoreAll StrategyType = "BackupOneRestoreAll"
	StrategyTypeDumpAndLoad         StrategyType = "DumpAndLoad"
)

// Defines how to back up and restore for a particular component. It
// must be one of `BackupAllRestoreAll`, `BackupOneRestoreAll`, or `DumpAndLoad`.
type Strategy struct {
	// The type of backup and restore strategy. The value can only be either
	// `BackupAllRestoreAll`, `BackupOneRestoreAll`, or `DumpAndLoad`.
	// Note, the `Pod` resource kind only supports the `BackupAllRestoreAll` strategy.
	// This is the union discriminator.
	// +unionDiscriminator
	Type StrategyType `json:"type"`

	// A strategy that backs up everything selected in
	// this component, and restores everything during restoration.
	// +optional
	BackupAllRestoreAll *BackupAllRestoreAll `json:"backupAllRestoreAll,omitempty"`

	// A strategy that only backs up volumes from one Pod
	// within this component, and are restored to all other Pods during
	// restoration. This strategy is used for applications that are deployed
	// in a high availability configuration of one primary and one or more secondaries. This strategy is
	// exclusively applicable to `StatefulSet` components that use a defined
	// `volumeClaimTemplate` resource to provision volumes.
	// +optional
	BackupOneRestoreAll *BackupOneRestoreAll `json:"backupOneRestoreAll,omitempty"`

	// A strategy where the backup and restore of a component is
	// achieved using application specific tools for dumping and loading data,
	// like `mysqldump` for MySQL or `pg_dump` for PostgreSQL. Dump files are
	// stored in a dedicated volume. Only the dedicated volume must be
	// selected to be backed up for this strategy. The dump target and load target
	// could be different. This strategy is exclusively applicable to `StatefulSet`
	// components that use a defined `volumeClaimTemplate` resource to provision volumes.
	// +optional
	DumpAndLoad *DumpAndLoad `json:"dumpAndLoad,omitempty"`
}

// Defines a strategy that backs up everything selected in
// this component, and restores everything during restoration.
type BackupAllRestoreAll struct {
	// A list of hooks that are executed before
	// backing up all selected volumes of this component. These are usually
	// the quiesce steps.
	// The execution target Pods are all Pods within this component.
	// +optional
	BackupPreHooks []HookSpec `json:"backupPreHooks,omitempty"`

	// A list of hooks that are executed after all
	// volumes of this component are backed up. These are usually the un-quiesce steps.
	// The execution target Pods are all Pods within this component.
	// +optional
	BackupPostHooks []HookSpec `json:"backupPostHooks,omitempty"`

	// A label selector that is used to select persistent
	// volumes that are backed up and restored within this component.
	// All persistent volumes are selected if this is not provided.
	// +optional
	VolumeSelector *metav1.LabelSelector `json:"volumeSelector,omitempty"`
}

// Defines a strategy that only backs up volumes from one Pod
// within this component, and these volumes are restored to all other Pods during
// restoration. This strategy is used for applications that are deployed
// in a high-availability configuration of one primary and one or more secondaries. This strategy is
// exclusively applicable to `StatefulSet` components that use
// a defined `volumeClaimTemplate` resource to provision volumes.
//
// If a component consists of multiple `Deployment` resources,
// all deployments must have exactly one replica,
// all replicas must have the same number of persistent volumes,
// and all persistent volumes must be defined in the same order.
// These volumes are defined in the `.spec.template.spec.volumes` field,
// and non-persistent volumes will be skipped.
//
// If a component consists of multiple `StatefulSet` resources,
// all `StatefulSet` resources must have the same number of volume claim templates,
// and all volume claim templates must follow the same order. They are defined
// in the `.spec.volumeClaimTemplates` field.
type BackupOneRestoreAll struct {
	// The name of the preferred `Deployment` or `StatefulSet` resource
	// that is used for backup. We selectthe  target Pod based on how this
	// component is composed.
	// For multi-`Deployment`, pick the only Pod created by this `Deployment` resource.
	// For multi-`StatefulSet`, pick the first Pod created by the target `StatefulSet` resource.
	// For single-`StatefulSet`, pick the second Pod created by the target `StatefulSet` resource.
	BackupTargetName string `json:"backupTargetName"`

	// A list of hooks that are executed before
	// backing up all selected volumes of this component. These are usually
	// the quiesce steps.
	// Hooks are only executed on the selected backup Pod.
	// +optional
	BackupPreHooks []HookSpec `json:"backupPreHooks,omitempty"`

	// A list of hooks that are executed after all
	// volumes of this component are backed up. These are usually the un-quiesce steps.
	// Hooks are only executed on selected backup Pod.
	// +optional
	BackupPostHooks []HookSpec `json:"backupPostHooks,omitempty"`

	// A label selector that is used to select all
	// persistent volumes that are backed up within the target Pod. It is
	// possible that the selector will select volumes outside of the target Pod, but
	// only volumes belonging to the target Pod are backed up. Those
	// volume backups are restored to all other volumes selected by the
	// selector during restoration. All persistent volumes are selected if
	// this is not provided.
	// +optional
	VolumeSelector *metav1.LabelSelector `json:"volumeSelector,omitempty"`
}

// Defines a strategy where backup and restore of a component is
// achieved using application specific tools for dumping and loading data,
// like `mysqldump` for MySQL or `pg_dump` for PostgreSQL. Dump files are
// stored in a dedicated volume. Only the dedicated volumes are
// selected to be backed up for this strategy. The dump target and load target
// could be different. This strategy is exclusively applicable to `StatefulSet`
// components that use a defined `volumeClaimTemplate` resource to provision volumes.
type DumpAndLoad struct {
	// The name of a preferred `Deployment` or `StatefulSet` resource that
	// is used to dump the component data. We select the target Pod based
	// on how this component is composed.
	// For `Deployment`, pick the only Pod created by the target `Deployment` resource.
	// For single-`StatefulSet`, pick the second Pod created by the target `StatefulSet` resource if
	// the replica number is greater than two. Otherwise, pick the only Pod.
	// For multi-`StatefulSet`, pick the first Pod created by the target `StatefulSet` resource.
	DumpTarget string `json:"dumpTarget"`

	// The name of the preferred `Deployment` or `StatefulSet` resource that
	// is used to load the component data. We select the target Pod based
	// on how this component is composed.
	// For `Deployment`, pick the only Pod created by target `Deployment` resource.
	// For `StatefulSet`, always pick the first Pod created by target `StatefulSet` resource.
	LoadTarget string `json:"loadTarget"`

	// A list of hooks that are used to dump the data of this
	// component into a dedicated volume.
	// The execution target Pod is one of the Pods selected from the `DumpTarget` field.
	// +optional
	DumpHooks []HookSpec `json:"dumpHooks,omitempty"`

	// A list of hooks that are executed after a
	// dedicated dump volume is backed up. These are usually clean up steps.
	// +optional
	BackupPostHooks []HookSpec `json:"backupPostHooks,omitempty"`

	// A list of hooks that are used to load the data of this
	// component from a dedicated volume. It might include clean up steps after
	// the load is completed.
	// The execution target Pod is one of the Pods selected from the `LoadTarget` field.
	// +optional
	LoadHooks []HookSpec `json:"loadHooks,omitempty"`

	// A label selector that must select dedicated
	// volumes that are used to dump and load the application data. Only one
	// volume must be selected in both the `DumpTarget` and `LoadTarget` fields.
	VolumeSelector metav1.LabelSelector `json:"volumeSelector,omitempty"`
}

// The desired behavior to take if hook execution runs into error.
// +kubebuilder:validation:Enum=Ignore;Fail
type HookFailurePolicy string

const (
	// The policy that states an error from a hook is acceptable and the backup can proceed.
	HookFailurePolicyIgnore HookFailurePolicy = "Ignore"
	// The policy that states an error from a hook is not acceptable and fails the backup.
	HookFailurePolicyFail HookFailurePolicy = "Fail"
)

// Defines how a hook is executed in a selected container, assuming
// the target Pod has been selected.
type HookSpec struct {
	// The name of this hook. This field is used to identify the status of hook execution,
	// and any errors that are encountered.
	Name string `json:"name"`

	// The container that this hook executes on. If unspecified, it executes on
	// the first container of the Pod.
	// +optional
	Container *string `json:"container,omitempty"`

	// The command to execute. The hook command to run.
	// For example, `["/sbin/fsfreeze", "--freeze"]`.
	Command []string `json:"command"`

	// The timeout of the hook in seconds. If unspecified,
	// the default value is `30`.
	// +optional
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty"`

	// The desired behavior to follow when the hook execution runs into an error.
	// Valid values are `Ignore` or `Fail`. If unspecified, the value will be `Fail`.
	// +optional
	OnError *HookFailurePolicy `json:"onError,omitempty"`

	// The number of retries for a hook execution. If unspecified,
	// the default value is 0 for GKE and 2 for GDC/GDCE. This does not apply
	// when HookFailurePolicy is set to Ignore, as no retry attempts will be
	// made in that case.
	// +optional
	RetryLimit *int32 `json:"retryLimit,omitempty"`
}

// Defines the status of this `ProtectedApplication` resource.
type ProtectedApplicationStatus struct {
	// Specifies whether this `ProtectedApplication` resource is ready to
	// backup. A `ProtectedApplication` resource is not ready if it contains any errors.
	// +optional
	ReadyToBackup *bool `json:"readyToBackup,omitempty"`

	// The errors relating to this protected application. For example,
	// one component configuration is invalid.
	// +optional
	Errors []ProtectedApplicationError `json:"error,omitempty"`
}

// Contains detailed error information for this
// `ProtectedApplication` resource.
type ProtectedApplicationError struct {
	// A camel case string that describes any error and is used
	// for machine parsing and tidy display.
	Reason string `json:"reason"`

	// A human-readable message indicating details about the error.
	Message string `json:"message"`
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Namespaced
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Ready To Backup",type="boolean",JSONPath=".status.readyToBackup"
// +kubebuilder:storageversion
// +gdcloud:manifest:relevant=false,oc=back

// Defines the schema for the `Protectedapplication` API.
type ProtectedApplication struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ProtectedApplicationSpec   `json:"spec,omitempty"`
	Status ProtectedApplicationStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// Contains a list of `ProtectedApplication` resources.
type ProtectedApplicationList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ProtectedApplication `json:"items"`
}

func init() {
	SchemeBuilder.Register(&ProtectedApplication{}, &ProtectedApplicationList{})
}
