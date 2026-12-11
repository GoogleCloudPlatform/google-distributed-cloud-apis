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

package conditions

import metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

// Catalog is implemented by every generated CRD condition catalog.
type Catalog interface {
	// Descriptor looks up metadata by (Type, Status, Reason).
	Descriptor(cond metav1.Condition) (Descriptor, bool)
	// ConditionTypes returns condition types in catalog order.
	ConditionTypes() []string
	// DefaultToUnknown reports whether an unset condType defaults to Unknown.
	DefaultToUnknown(condType string) bool
	// AggregateStatusOf returns the sub-conditions aggregated into condType.
	AggregateStatusOf(condType string) []string
	// DefaultCondition builds the zero-arg condition for (condType, status).
	DefaultCondition(obj metav1.Object, condType string, status metav1.ConditionStatus) (metav1.Condition, bool)
}
