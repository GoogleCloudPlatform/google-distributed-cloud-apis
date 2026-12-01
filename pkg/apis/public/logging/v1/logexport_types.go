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
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

const (
	// LogTypeOperational selects operational logs.
	LogTypeOperational LogType = "operational"
	// LogTypeAudit selects audit logs.
	LogTypeAudit LogType = "audit"
)

// Defines the specification or expected state of the `LogExport` resource.
type LogExportSpec struct {
	// The type of logs to export. Accepted values are `operational` and `audit`.
	// Audit export is allowed only in the `infra-obs` and `platform-obs` namespaces.
	// This field is immutable.
	// +kubebuilder:validation:Enum=operational;audit
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="spec.logType is immutable"
	LogType LogType `json:"logType"`

	// The receiver of the exported logs. Exactly one destination must be set.
	Destination LogExportDestination `json:"destination"`
}

// Defines the receiver of a `LogExport`. Exactly one field must be set.
// +kubebuilder:validation:XValidation:rule="[has(self.otlp)].filter(x, x).size() == 1",message="exactly one destination must be set"
type LogExportDestination struct {
	// An OpenTelemetry Protocol (OTLP) over HTTP receiver.
	// +optional
	OTLP *OTLPDestination `json:"otlp,omitempty"`
}

// Defines an OTLP/HTTP receiver.
type OTLPDestination struct {
	// The HTTPS base URL of the receiver, for example
	// `https://telemetry.example.com:4318`. The exporter appends `/v1/logs`.
	// The URL must not contain user info, a query, or a fragment.
	// +kubebuilder:validation:MaxLength=512
	// +kubebuilder:validation:XValidation:rule="isURL(self) && url(self).getScheme() == 'https' && self.matches('^https://[A-Za-z0-9.-]+(:[0-9]{1,5})?(/[A-Za-z0-9._~/-]*)?$')",message="endpoint must be a valid https URL with safe characters"
	// +kubebuilder:validation:XValidation:rule="!self.contains('@') && !self.contains('?') && !self.contains('#')",message="no userinfo, query, or fragment"
	// +kubebuilder:validation:XValidation:rule="!self.matches('/v1/logs/?$')",message="omit /v1/logs suffix"
	// +kubebuilder:validation:XValidation:rule="self.matches('^https://[A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?([.][A-Za-z0-9]([A-Za-z0-9-]*[A-Za-z0-9])?)*(:[0-9]+)?(/.*)?$')",message="endpoint host must be dot-separated DNS labels"
	// +kubebuilder:validation:XValidation:rule="!isURL(self) || url(self).getPort().size() == 0 || (int(url(self).getPort()) >= 1 && int(url(self).getPort()) <= 65535)",message="endpoint port must be between 1 and 65535"
	// IPv6 literal hosts are out of scope for v1; the safe charset rejects them.
	Endpoint string `json:"endpoint"`

	// The TLS settings for the connection. When not set, the receiver's
	// server certificate is verified against the system CA bundle.
	// +optional
	TLS *OTLPTLS `json:"tls,omitempty"`

	// The authentication settings for the connection.
	// +optional
	Auth *OTLPAuth `json:"auth,omitempty"`
}

// Defines the TLS settings of an OTLP receiver.
// +kubebuilder:validation:XValidation:rule="has(self.secretRef.name) && self.secretRef.name.size() > 0",message="tls.secretRef.name must not be empty"
type OTLPTLS struct {
	// The Secret in the same namespace that holds the TLS material.
	// Key `ca.crt` verifies the server certificate. Keys `tls.crt` and
	// `tls.key`, when present, enable mutual TLS.
	SecretRef corev1.LocalObjectReference `json:"secretRef"`
}

// Defines the authentication settings of an OTLP receiver. At most one of
// `bearerTokenSecretRef` and `token` can be set.
// +kubebuilder:validation:XValidation:rule="!has(self.bearerTokenSecretRef) || !has(self.token)",message="at most one of auth.bearerTokenSecretRef and auth.token may be set"
// +kubebuilder:validation:XValidation:rule="!has(self.bearerTokenSecretRef) || (has(self.bearerTokenSecretRef.name) && self.bearerTokenSecretRef.name.size() > 0)",message="auth.bearerTokenSecretRef.name must not be empty"
// +kubebuilder:validation:XValidation:rule="(!has(self.bearerTokenSecretRef) && !has(self.token)) || !has(self.headers) || self.headers.all(h, h.name.lowerAscii() != 'authorization')",message="auth.headers cannot set Authorization when auth.bearerTokenSecretRef or auth.token is set"
// +kubebuilder:validation:XValidation:rule="!has(self.headers) || self.headers.all(h1, self.headers.filter(h2, h2.name.lowerAscii() == h1.name.lowerAscii()).size() == 1)",message="auth.headers must not contain duplicate header names"
type OTLPAuth struct {
	// The Secret in the same namespace that holds a bearer token in key `token`.
	// The exporter sends it in the `Authorization: Bearer` header.
	// +optional
	BearerTokenSecretRef *corev1.LocalObjectReference `json:"bearerTokenSecretRef,omitempty"`

	// An identity token that the log processor gets from the instance metadata
	// server of its node, sends in the `Authorization: Bearer` header, and
	// refreshes before expiry. Requires an environment that provides an
	// instance metadata server. Supported only in the `infra-obs` and
	// `platform-obs` namespaces; in other namespaces the LogExport has
	// condition Ready=False with reason NotSupported. The platform must enable
	// this option on the cluster; otherwise the LogExport has condition
	// Ready=False with reason CloudExportDisabled.
	// +optional
	Token *OTLPToken `json:"token,omitempty"`

	// Custom HTTP headers to send with each OTLP request, up to 32 headers
	// totaling at most 8,192 bytes of names and values. Cannot include
	// `Authorization` when `bearerTokenSecretRef` or `token` is set.
	// +optional
	// +kubebuilder:validation:MaxItems=32
	Headers []OTLPHeader `json:"headers,omitempty"`
}

// Defines an identity token that the log processor gets from the instance
// metadata server of its node.
type OTLPToken struct {
	// The audience (`aud` claim) of the identity token: 1 to 256 visible ASCII
	// characters other than `"`, `'`, `\`, `#`, `{`, and `}`.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=256
	// +kubebuilder:validation:Pattern="^[!$%&(-\\[\\]-z|~]+$"
	Audience string `json:"audience"`
}

// Defines a custom HTTP header for an OTLP receiver. Exactly one of `value`
// and `valueFrom` must be set.
// +kubebuilder:validation:XValidation:rule="(has(self.value) && self.value.size() > 0) != has(self.valueFrom)",message="exactly one of value and valueFrom must be set"
type OTLPHeader struct {
	// Name of the HTTP header. Cannot be `Content-Type`, `Content-Encoding`,
	// `Content-Length`, `Transfer-Encoding`, or `Connection`, in any letter
	// case. A `Host` header replaces the Host sent to the receiver; the
	// connection still goes to the endpoint address.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=256
	// +kubebuilder:validation:Pattern="^[a-zA-Z0-9!#$%&'*+\\-.^_`|~]+$"
	// +kubebuilder:validation:XValidation:rule="!(self.lowerAscii() in ['content-type', 'content-encoding', 'content-length', 'transfer-encoding', 'connection'])",message="header name is reserved by the OTLP transport"
	Name string `json:"name"`

	// Inline value of the HTTP header. It is stored in plain text in the
	// LogExport and visible to anyone who can read the LogExport, including
	// the `logexport-viewer` role. Use `valueFrom` for secrets.
	// +optional
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=8192
	// +kubebuilder:validation:Pattern="^[\\t -~]*[!-~][\\t -~]*$"
	Value string `json:"value,omitempty"`

	// Source for the header value.
	// +optional
	ValueFrom *OTLPHeaderValueFrom `json:"valueFrom,omitempty"`
}

// Defines the source for an OTLP header value.
// +kubebuilder:validation:XValidation:rule="has(self.secretKeyRef.name) && self.secretKeyRef.name.size() > 0 && has(self.secretKeyRef.key) && self.secretKeyRef.key.size() > 0",message="secretKeyRef.name and secretKeyRef.key must not be empty"
type OTLPHeaderValueFrom struct {
	// Selects a key of a Secret in the same namespace.
	SecretKeyRef OTLPSecretKeySelector `json:"secretKeyRef"`
}

// Selects a key of a Secret in the same namespace as the `LogExport`. The
// Secret and the key must exist.
// +structType=atomic
type OTLPSecretKeySelector struct {
	// The name of the Secret.
	Name string `json:"name"`

	// The key in the Secret whose value is sent as the header value.
	Key string `json:"key"`
}

// Defines the observed state of the `LogExport` resource.
type LogExportStatus struct {
	// The generation of the spec that the controller last processed.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// The ID of this export in the log processor configuration, metrics, and
	// drop logs. The format is `logexport_<namespace>_<name>`.
	// +optional
	ExportID string `json:"exportID,omitempty"`

	// The observed state of the `LogExport` resource.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:subresource:status
// +kubebuilder:validation:XValidation:rule="self.metadata.name.size() <= 63",message="metadata.name must be at most 63 characters"
// +gdcloud:manifest:relevant=false,oc=log
// Defines the Schema for the `LogExport` API.
// +genclient
// This API streams the logs of its namespace to one external receiver.
// The namespace selects the scope: `infra-obs` exports Infrastructure Operator
// logs, `platform-obs` exports Platform Administrator logs, and a project
// namespace exports the operational logs of that project.
type LogExport struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              LogExportSpec   `json:"spec"`
	Status            LogExportStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// Contains a list of `LogExport` objects.
type LogExportList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []LogExport `json:"items"`
}

func init() {
	SchemeBuilder.Register(&LogExport{}, &LogExportList{})
}
