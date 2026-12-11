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

// Common condition types used by resourcemanager API objects.
const (
	ReadyCondition = "Ready"

	// InfraReadyCondition is the condition type that indicates local infrastructure,
	// namespaces, and service accounts have been successfully created on the
	// management plane and local infrastructure control plane.
	InfraReadyCondition = "InfraReady"

	// PropagatedCondition is the condition type that indicates the resource is fully propagated
	// to all user clusters.
	PropagatedCondition = "Propagated"

	TerminatingCondition = "Terminating"

	// InfraTerminatingCondition is the condition type that indicates local infrastructure,
	// credentials, and service accounts are being deleted by RL1.
	InfraTerminatingCondition = "InfraTerminating"

	// RemoteTerminatingCondition is the condition type that indicates remote user cluster
	// resources are being pruned by RL2.
	RemoteTerminatingCondition = "RemoteTerminating"
)

const (
	// RemoteProjectFinalizer is the finalizer used by RL2 to ensure remote user
	// cluster resources are cleaned up before project deletion completes.
	RemoteProjectFinalizer = "remote.project.finalizers." + Group

	// RemotePSAFinalizer is the finalizer used by RL2 for remote service account cleanup.
	RemotePSAFinalizer = "remote.psa.finalizers." + Group
)
