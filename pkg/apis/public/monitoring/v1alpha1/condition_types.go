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

// MonitoringTarget Conditions
const (
	MonitoringTargetReady = "Ready"
)

// MetricsExport Conditions
const (
	// MetricsExportReady indicates that the MetricsExport is valid and has been
	// written to the gateway configuration. Gateway pods load that
	// configuration asynchronously, so Ready confirms neither that they
	// already export the route nor that the destination accepts the data.
	MetricsExportReady = "Ready"
)

// MetricsExport Condition Reasons
const (
	// ReasonRouteConfigInvalid indicates that the MetricsExport spec or a
	// referenced Secret failed validation, or that MetricsExports are not
	// supported in the MetricsExport's namespace.
	ReasonRouteConfigInvalid = "RouteConfigInvalid"

	// ReasonRouteApplied indicates that the route was validated and added to the
	// gateway configuration.
	ReasonRouteApplied = "RouteApplied"

	// ReasonRouteSecretNotFound indicates that a referenced Secret (header, CA or
	// client certificate) does not exist in the MetricsExport's namespace, or
	// exists without the required data.
	ReasonRouteSecretNotFound = "SecretNotFound"

	// ReasonProjectNotFound indicates that the Project of the user project
	// namespace that holds the MetricsExport is being deleted. A platform-obs
	// MetricsExport never reports this reason because it does not look up the
	// Projects it lists.
	ReasonProjectNotFound = "ProjectNotFound"

	// ReasonRouteExporterFailed indicates that the controller could not read a
	// referenced Secret or a Project named after the MetricsExport's namespace,
	// or could not update the gateway configuration.
	ReasonRouteExporterFailed = "ExporterFailed"
)
