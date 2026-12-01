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

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// MetricsExportSecretLabel is the label key that must be set to "true" on any
// Secret referenced by a MetricsExport (headerSecretRef, caSecretRef, or
// clientCertificateSecretRef). Requiring the label makes exporting a Secret an
// explicit opt-in, so a MetricsExport cannot send the contents of an arbitrary
// Secret in its namespace to a remote endpoint.
const MetricsExportSecretLabel = "monitoring.gdc.goog/metricsexport-secret"

// MetricsExportTLSConfig defines TLS configuration for the export destination.
type MetricsExportTLSConfig struct {
	// InsecureSkipVerify disables verification of the destination server's
	// certificate chain and host name. It is only allowed when all of the
	// route's projects (spec.projects, or its namespace by default) are
	// infra-obs or platform-obs, and is rejected when they include any user
	// project, even one that does not exist yet.
	// +optional
	InsecureSkipVerify bool `json:"insecureSkipVerify,omitempty"`

	// CASecretRef references a Secret in the MetricsExport's namespace that
	// contains the PEM-encoded CA bundle used to verify the destination
	// server's certificate. The bundle is read from the ca.crt key; tls.crt,
	// ca-bundle.crt, ca.pem and cert.pem are also accepted. The Secret must
	// carry label monitoring.gdc.goog/metricsexport-secret="true".
	// +optional
	CASecretRef *corev1.LocalObjectReference `json:"caSecretRef,omitempty"`

	// ClientCertificateSecretRef references a Secret in the MetricsExport's
	// namespace that contains the PEM-encoded client certificate (tls.crt) and
	// matching private key (tls.key) used for mutual TLS. The Secret must
	// carry label monitoring.gdc.goog/metricsexport-secret="true".
	// +optional
	ClientCertificateSecretRef *corev1.LocalObjectReference `json:"clientCertificateSecretRef,omitempty"`
}

// MetricsExportDestination defines the OTLP receiver that metrics are exported
// to. Metrics are sent in OTLP format (Format must be OTLP, the default), as
// protobuf-encoded OTLP/HTTP or as OTLP/gRPC (see Protocol), so Endpoint must
// accept OTLP metrics. Prometheus remote write endpoints are not supported.
type MetricsExportDestination struct {
	// Endpoint is the destination http:// or https:// URL of the OTLP receiver.
	// http:// URLs send data without TLS and are only allowed when all of the
	// route's projects (spec.projects, or its namespace by default) are
	// infra-obs or platform-obs; a route whose projects include any user
	// project, even one that does not exist yet, requires https://.
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Pattern="^https?://.+"
	Endpoint string `json:"endpoint"`

	// Format is the format that metrics are exported in. OTLP, the default, is
	// the only supported format.
	// +kubebuilder:default:=OTLP
	// +optional
	Format MetricsExportFormat `json:"format,omitempty"`

	// Protocol is the OTLP protocol used to send data to Endpoint: HTTP or
	// HTTPS for OTLP/HTTP, or GRPC for OTLP/gRPC. With HTTP or HTTPS, an
	// Endpoint with a path is used as the full metrics URL and an Endpoint
	// without a path gets /v1/metrics appended; the port may be omitted. With
	// GRPC, Endpoint must include the port, for example
	// https://collector.example.com:4317, and its path is ignored. The
	// Endpoint scheme selects the transport security: https:// uses TLS and
	// http:// sends data without TLS. HTTPS requires an https:// Endpoint.
	// +kubebuilder:validation:Required
	Protocol MetricsExportProtocol `json:"protocol"`

	// Headers are non-sensitive HTTP or gRPC headers added to export requests,
	// such as X-Scope-OrgID. Use HeaderSecretRef for credentials such as
	// Authorization tokens or API keys.
	// +optional
	Headers map[string]string `json:"headers,omitempty"`

	// HeaderSecretRef references a Secret in the MetricsExport's namespace
	// whose key-value pairs are added as HTTP or gRPC headers on export
	// requests (for example Authorization tokens or API keys). The Secret must
	// carry label monitoring.gdc.goog/metricsexport-secret="true".
	// +optional
	HeaderSecretRef *corev1.LocalObjectReference `json:"headerSecretRef,omitempty"`

	// TLS specifies the TLS configuration for connecting to the destination endpoint.
	// +optional
	TLS *MetricsExportTLSConfig `json:"tls,omitempty"`
}

// MetricsExportFormat is the format that metrics are exported in.
// +kubebuilder:validation:Enum=OTLP
type MetricsExportFormat string

const (
	// MetricsExportFormatOTLP exports metrics in OpenTelemetry Protocol (OTLP)
	// format.
	MetricsExportFormatOTLP MetricsExportFormat = "OTLP"
)

// MetricsExportProtocol is the OTLP protocol used to export metrics to the
// destination endpoint.
// +kubebuilder:validation:Enum=HTTP;HTTPS;GRPC
type MetricsExportProtocol string

const (
	// MetricsExportProtocolHTTP exports with OTLP/HTTP; the endpoint scheme
	// selects TLS (https://) or plaintext (http://).
	MetricsExportProtocolHTTP MetricsExportProtocol = "HTTP"
	// MetricsExportProtocolHTTPS exports with OTLP/HTTP over TLS; the
	// endpoint must be an https:// URL.
	MetricsExportProtocolHTTPS MetricsExportProtocol = "HTTPS"
	// MetricsExportProtocolGRPC exports with OTLP/gRPC; the endpoint scheme
	// selects TLS (https://) or plaintext (http://).
	MetricsExportProtocolGRPC MetricsExportProtocol = "GRPC"
)

// MetricsExportSpec defines the desired state of MetricsExport for GDC Air-gapped (GDCag).
// Metrics are exported only in OpenTelemetry Protocol (OTLP) format, so the
// destination must be an OTLP receiver, such as an OpenTelemetry Collector or a
// backend with native OTLP ingestion. Prometheus remote write is not supported.
type MetricsExportSpec struct {
	// Projects specifies the IDs of the projects whose metrics are exported. If
	// omitted or empty, it defaults to the namespace of the MetricsExport.
	// A MetricsExport in the infra-obs namespace can only export infra-obs; a
	// MetricsExport in the platform-obs namespace can export platform-obs and
	// user projects, but not infra-obs; a MetricsExport in a user project
	// namespace can only export that project. A platform-obs MetricsExport does
	// not look up the Projects it lists: it filters metrics by project ID, so a
	// listed project that does not exist yet or is being deleted does not fail
	// the MetricsExport, and its metrics are exported whenever the project
	// emits them.
	// +optional
	Projects []string `json:"projects,omitempty"`

	// MetricAllowlist specifies RE2 regular expressions matched against metric
	// names; a metric is exported when its name matches any entry. Patterns are
	// not anchored: "http_requests" also matches "http_requests_total", so use
	// ^ and $ to match whole names. Catch-all wildcards ("*", ".*", ".+",
	// "^.*$", "^.+$") are rejected. If omitted or empty, no metrics are exported
	// and the route reports Ready=False with reason RouteConfigInvalid.
	// +optional
	MetricAllowlist []string `json:"metricAllowlist,omitempty"`

	// Destination defines the remote endpoint to which metrics are exported.
	// +kubebuilder:validation:Required
	Destination MetricsExportDestination `json:"destination"`
}

// MetricsExportStatus defines the observed state of MetricsExport.
type MetricsExportStatus struct {
	// Conditions represents the latest available observations of the
	// MetricsExport's current state. The Ready condition reports whether the
	// route is valid and has been written to the gateway configuration, which
	// gateway pods then load asynchronously.
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// ObservedGeneration is the most recent generation observed for this MetricsExport.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,shortName=mexp;me
// +kubebuilder:printcolumn:name="Projects",type=string,JSONPath=`.spec.projects`
// +kubebuilder:printcolumn:name="Endpoint",type=string,JSONPath=`.spec.destination.endpoint`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Age",type=date,JSONPath=`.metadata.creationTimestamp`

// MetricsExport defines routing and export configuration for project metrics in GDC Air-gapped (GDCag).
// Create it in the infra-obs namespace (Infrastructure Operator), the
// platform-obs namespace (Platform Administrator), or a user project
// namespace (Application Operator). On the root admin cluster, only the
// infra-obs namespace is supported.
// +gdcloud:manifest:relevant=false,oc=mon
// +genclient
type MetricsExport struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// +kubebuilder:validation:Required
	Spec MetricsExportSpec `json:"spec"`

	// +optional
	Status MetricsExportStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// MetricsExportList contains a list of MetricsExport.
type MetricsExportList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []MetricsExport `json:"items"`
}

func init() {
	SchemeBuilder.Register(&MetricsExport{}, &MetricsExportList{})
}
