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

package v2

const (
	// ReadyStatusType is the condition type that indicates the overall
	// readiness of a resource.
	ReadyStatusType = "Ready"
	// PropagatedStatusType is the condition type that indicates the resource
	// is fully propagated to all user clusters.
	PropagatedStatusType = "Propagated"
)

const (
	// ReadyCondition is the condition type that indicates the overall
	// readiness of a resource.
	ReadyCondition = "Ready"
	// InvalidReason indicates the resource is invalid.
	InvalidReason = "Invalid"
	// ReconciledReason indicates the resource is reconciled successfully.
	ReconciledReason = "Reconciled"
	// ReconcileSkippedReason indicates the resource is skipped reconciled successfully.
	ReconcileSkippedReason = "ReconcileSkipped"
	// KubernetesClientErrorReason indicates an error is returned when the k8s client
	// performs read or write action.
	KubernetesClientErrorReason = "KubernetesClientError"
	// InternalErrorReason indicates an error from the controller itself.
	InternalErrorReason = "InternalError"
)

const (
	// PropagatedCondition is the condition type that indicates the resource is fully propagated
	// to all user clusters.
	PropagatedCondition = "Propagated"
	// PropagatedReason indicates that the resource was successfully propagated.
	PropagatedReason = "Propagated"
	// PropagatingReason indicates that the resource was not successfully
	// propagated to all clusters.
	PropagatingReason = "Propagating"
	// PropagationFailedReason indicates that the resource was not successfully
	// propagated.
	PropagationFailedReason = "PropagationFailed"
	// PropagationUnitFailedReason indicates that the resource units reconciliation failed.
	PropagationUnitFailedReason = "PropagationUnitFailed"
)

// Following group contains terminating condition types and reasons.
const (
	// TerminatingCondition is the condition type that indicates that the resource is being
	// deleted.
	TerminatingCondition = "Terminating"
	// TerminatingFailedReason indicates the resource terminating process failed.
	TerminatingFailedReason = "TerminatingFailed"
	// TerminatingReason indicates the resource is being deleted,
	// the condition message explains what blocks resource deletion.
	TerminatingReason = "Terminating"
)

// Phases for KeycloakBackupPlan.
const (
	// BackupPlanPhasePending indicates the backup plan is awaiting reconciliation.
	BackupPlanPhasePending BackupPlanPhase = "Pending"
	// BackupPlanPhaseReady indicates the backup plan is active and scheduled.
	BackupPlanPhaseReady BackupPlanPhase = "Ready"
	// BackupPlanPhaseInProgress indicates a scheduled backup is currently running.
	BackupPlanPhaseInProgress BackupPlanPhase = "InProgress"
	// BackupPlanPhasePaused indicates automated backups under the plan are suspended.
	BackupPlanPhasePaused BackupPlanPhase = "Paused"
	// BackupPlanPhaseError indicates a configuration or downstream DBS error.
	BackupPlanPhaseError BackupPlanPhase = "Error"
)

// Phases for KeycloakBackup.
const (
	// BackupPhasePending indicates the on-demand backup request is queued.
	BackupPhasePending BackupPhase = "Pending"
	// BackupPhaseInProgress indicates snapshot and WAL archiving are in progress.
	BackupPhaseInProgress BackupPhase = "InProgress"
	// BackupPhaseSucceeded indicates the backup completed successfully.
	BackupPhaseSucceeded BackupPhase = "Succeeded"
	// BackupPhaseFailed indicates the backup snapshot failed.
	BackupPhaseFailed BackupPhase = "Failed"
)

// Phases for KeycloakRestore.
const (
	// RestorePhasePending indicates the restore request is queued.
	RestorePhasePending RestorePhase = "Pending"
	// RestorePhaseInProgress indicates the restore workflow is executing.
	RestorePhaseInProgress RestorePhase = "InProgress"
	// RestorePhaseCloningDatabase indicates a fresh cloned DBCluster is being provisioned from the backup repository.
	RestorePhaseCloningDatabase RestorePhase = "CloningDatabase"
	// RestorePhaseSwappingEndpoints indicates Keycloak database connection configuration is being swapped to the restored database.
	RestorePhaseSwappingEndpoints RestorePhase = "SwappingEndpoints"
	// RestorePhaseRollingBack indicates the restore failed and the instance is reverting to the original database.
	RestorePhaseRollingBack RestorePhase = "RollingBack"
	// RestorePhaseSucceeded indicates point-in-time / snapshot disaster recovery completed successfully.
	RestorePhaseSucceeded RestorePhase = "Succeeded"
	// RestorePhaseFailed indicates the restore operation encountered an error.
	RestorePhaseFailed RestorePhase = "Failed"
)

// Condition Types for Keycloak backup & restore CRDs.
const (
	// ConditionTypeReady indicates the overall readiness of the resource.
	ConditionTypeReady = "Ready"
	// ConditionTypeExportReady indicates the export readiness of the resource.
	ConditionTypeExportReady = "ExportReady"
	// ConditionTypeProgressing indicates an operation is actively executing.
	ConditionTypeProgressing = "Progressing"
	// ConditionTypeDegraded indicates the resource is in a degraded or unhealthy state.
	ConditionTypeDegraded = "Degraded"
	// ConditionTypeSucceeded indicates the requested operation completed successfully.
	ConditionTypeSucceeded = "Succeeded"
	// ConditionTypeFailed indicates the requested operation failed.
	ConditionTypeFailed = "Failed"
)

// Condition Reasons for Keycloak backup & restore CRDs.
const (
	// ReasonBackupPlanReady indicates the backup plan is synced with the downstream DBS backup plan.
	ReasonBackupPlanReady = "BackupPlanReady"
	// ReasonBackupPlanPaused indicates the backup plan schedule is paused.
	ReasonBackupPlanPaused = "BackupPlanPaused"
	// ReasonUnmanagedBackupPlan indicates a KeycloakBackupPlan was created manually or does not match the 1:1 companion naming convention.
	ReasonUnmanagedBackupPlan = "UnmanagedBackupPlan"
	// ReasonBackupInProgress indicates a backup snapshot is currently in progress.
	ReasonBackupInProgress = "BackupInProgress"
	// ReasonBackupSucceeded indicates the backup snapshot completed successfully.
	ReasonBackupSucceeded = "BackupSucceeded"
	// ReasonBackupFailed indicates the backup snapshot failed.
	ReasonBackupFailed = "BackupFailed"
	// ReasonExportFailed indicates the export failed.
	ReasonExportFailed = "ExportFailed"
	// ReasonRestoreCloning indicates DBCluster cloning from backup repository is underway.
	ReasonRestoreCloning = "CloningDatabase"
	// ReasonRestoreSwapping indicates Keycloak pods and DB credentials are being updated.
	ReasonRestoreSwapping = "SwappingEndpoints"
	// ReasonRestoreRollingBack indicates Keycloak restore failure triggered automated rollback.
	ReasonRestoreRollingBack = "RollingBack"
	// ReasonRestoreSucceeded indicates database restore and Keycloak reconnection completed successfully.
	ReasonRestoreSucceeded = "RestoreSucceeded"
	// ReasonRestoreFailed indicates the restore operation failed.
	ReasonRestoreFailed = "RestoreFailed"
	// ReasonInvalidConfiguration indicates validation or configuration error on the resource.
	ReasonInvalidConfiguration = "InvalidConfiguration"
)
