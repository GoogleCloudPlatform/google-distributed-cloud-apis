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

// Defines the template that the `VirtualMachineBackupPlans` use for deriving common parameters.
type VirtualMachineBackupPlanTemplateSpec struct {
	// The name of a `BackupRepository` resource.
	BackupRepository string `json:"backupRepository"`
}

// Defines the observed state of `VirtualMachineBackupPlanTemplate`.
type VirtualMachineBackupPlanTemplateStatus struct{}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName={vmbackupplantemplate, vmbackupplantemplates}
// +kubebuilder:deprecatedversion:warning="virtualmachine.gdc.goog/v1 VirtualMachineBackupPlanTemplate is being deprecated; it continues to work until at least November 2, 2027. Use spec.backupConfig.backupRepository on VirtualMachineBackupPlan instead."
// The `VirtualMachineBackupPlanTemplates` API schema.
//
// Deprecated: `VirtualMachineBackupPlanTemplate` is being deprecated. It
// continues to work until at least November 2, 2027; after that, new templates
// might no longer be accepted. Set `spec.backupConfig.backupRepository`
// directly on `VirtualMachineBackupPlan` instead.
// +gdcloud:manifest:relevant=false,oc=back
// +genclient
type VirtualMachineBackupPlanTemplate struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   VirtualMachineBackupPlanTemplateSpec   `json:"spec,omitempty"`
	Status VirtualMachineBackupPlanTemplateStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
// Contains a list of VirtualMachineBackupPlanTemplate.
type VirtualMachineBackupPlanTemplateList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []VirtualMachineBackupPlanTemplate `json:"items"`
}

func init() {
	SchemeBuilder.Register(&VirtualMachineBackupPlanTemplate{}, &VirtualMachineBackupPlanTemplateList{})
}
