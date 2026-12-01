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

const (
	EnableMTLSLabel    = "monitoring.gdc.goog/enable-mtls"
	AllNamespacesLabel = "monitoring.gdc.goog/all-namespaces"
)

// podMetricsEndpoints and metricsEndpoint are resolved by precedence rather
// than by a CEL mutual-exclusivity rule: podMetricsEndpoints is a value struct,
// so Go clients always send it and CRD defaulting then fills it in, which makes
// has(self.podMetricsEndpoints) an unreliable signal. The monitoringtarget
// helmvalidator rejects charts that set both.

// Defines the specification or expected state of the `MonitoringTarget` object.
// Set either `podMetricsEndpoints` or `metricsEndpoint`, not both. When
// `metricsEndpoint` is set, `podMetricsEndpoints` fields must not be set; only
// the values the API server fills in by default are tolerated.
type MonitoringTargetSpec struct {
	// The matching pattern that identifies targets for this job.
	Selector MonitoringTargetSelectors `json:"selector,omitempty"`

	// Legacy pod metrics endpoint definition (retained for backward compatibility).
	// Must not be set together with metricsEndpoint.
	PodMetricsEndpoints MonitoringTargetPodMetricsEndpoints `json:"podMetricsEndpoints,omitempty"`

	// MetricsEndpoint defines generalized scrape configuration supporting non-pod roles.
	// Must not be set together with podMetricsEndpoints.
	// +optional
	MetricsEndpoint *MonitoringTargetMetricsEndpoint `json:"metricsEndpoint,omitempty"`
}

// Provides selectors that determine which pods to monitor.
type MonitoringTargetSelectors struct {
	// The clusters to consider for this job. The default configuration is to
	// consider all the clusters applicable to the project. The relationship
	// between different clusters is an `OR` relationship. For example, the
	// value `["admin", "system"]` indicates to consider the admin cluster `OR`
	// the system cluster.
	MatchClusters []string `json:"matchClusters,omitempty"`

	// The pod labels to consider for this job. The default configuration is to
	// consider no filter based on labels. The relationship between different
	// pairs is an `AND` relationship, so all pairs are considered.
	MatchLabels map[string]string `json:"matchLabels,omitempty"`

	// The annotations to consider for this job. The default configuration is
	// to consider no filter based on annotations. The relationship between
	// different pairs is an `AND` relationship, so all pairs are considered.
	MatchAnnotations map[string]string `json:"matchAnnotations,omitempty"`
}

// Configures the metric endpoints for scraped pods.
type MonitoringTargetPodMetricsEndpoints struct {
	// The port from which metrics are scraped.
	Port MonitoringTargetPodMetricsPort `json:"port,omitempty"`

	// The path from which metrics are scraped.
	Path MonitoringTargetPodMetricsPath `json:"path,omitempty"`

	// The scheme to use when scraping metrics.
	Scheme MonitoringTargetPodMetricsScheme `json:"scheme,omitempty"`

	// The query parameters to use when scraping metrics from the `path`.
	Params map[string][]string `json:"params,omitempty"`

	// The frequency for Prometheus to scrape the metric endpoints defined in
	// the `podMetricsEndpoints` field.
	// +kubebuilder:default="60s"
	ScrapeInterval string `json:"scrapeInterval,omitempty"`

	// The time for Prometheus to wait for the response from the metric
	// endpoints defined in the `podMetricsEndpoints` field.
	// +kubebuilder:default="10s"
	ScrapeTimeout string `json:"scrapeTimeout,omitempty"`

	// The filter for either including (`allowlist`) or excluding (`denylist`)
	// metrics based on labels.
	MetricsRelabelings []MonitoringTargetMetricsRelabeling `json:"metricsRelabelings,omitempty"`

	// IPAddress is for configuring static IP addresses to scrape.
	IPAddresses []string `json:"ipAddresses,omitempty"`

	// Provide a custom TLS configuration. This is provided for workloads outside of kubernetes
	// that need to be scraped.
	TLSConfig *TLSConfig `json:"tlsConfig,omitempty"`

	// Credentials to provide to the scrape endpoint.
	AuthCredential string `json:"authCredential,omitempty"`
}

type TLSConfig struct {
	// Text of the CA cert to use for the targets.
	CA string `json:"ca,omitempty"`

	// Text of the client cert file for the targets.
	Cert string `json:"cert,omitempty"`

	// Used to verify the hostname for the targets.
	ServerName string `json:"server_name,omitempty"`
}

// Determines the port to use for scraping metrics from pods.
type MonitoringTargetPodMetricsPort struct {
	// The port to collect metrics from. If annotations are provided, they take
	// priority over this field.
	// +kubebuilder:default=80
	Value int `json:"value,omitempty"`

	// The port to collect metrics from using annotations.
	Annotation string `json:"annotation,omitempty"`
}

// Determines the path to use for scraping metrics from pods.
type MonitoringTargetPodMetricsPath struct {
	// The path to collect metrics from. If annotations are provided, they take
	// priority over this field.
	// +kubebuilder:default="/metrics"
	Value string `json:"value,omitempty"`

	// The path to collect metrics from using annotations.
	Annotation string `json:"annotation,omitempty"`
}

// Determines the scheme to use for scraping metrics from pods.
type MonitoringTargetPodMetricsScheme struct {
	// The scheme to use when collecting metrics. If annotations are provided,
	// they take priority over this field.
	// +kubebuilder:default="http"
	// +kubebuilder:validation:Enum=http;https
	Value string `json:"value,omitempty"`

	// The scheme to use when collecting metrics using annotations.
	Annotation string `json:"annotation,omitempty"`
}

// Defines a filter for keeping or discarding metrics based on labels.
type MonitoringTargetMetricsRelabeling struct {
	// The selected values from existing labels. The content is concatenated
	// using the `separator` and matched against the `regex` expression for the
	// `replace`, `keep`, and `drop` actions.
	SourceLabels []string `json:"sourceLabels,omitempty"`

	// The separator value placed between concatenated source label values.
	Separator string `json:"separator,omitempty"`

	// The regular expression to match the extracted value.
	Regex string `json:"regex,omitempty"`

	// The action to perform when the `regex` expression matches the extracted
	// value.
	Action string `json:"action,omitempty"`

	// The label to which to write the resulting value in a `replace` action.
	// This field is mandatory for `replace` actions. Capture groups of regular
	// expressions are available.
	TargetLabel string `json:"targetLabel,omitempty"`

	// The replacement value to use if the regular expression matches the
	// extracted value in a `replace` action. Capture groups of regular
	// expressions are available.
	Replacement string `json:"replacement,omitempty"`
}

// ScrapeRole defines the Kubernetes Service Discovery role.
// The spellings are passed verbatim to Prometheus' kubernetes_sd_config and
// must match the roles it accepts.
// +kubebuilder:validation:Enum=pod;service;node;endpoints;endpointslice;ingress
type ScrapeRole string

// The Kubernetes service discovery roles a MonitoringTarget can use.
const (
	ScrapeRolePod           ScrapeRole = "pod"
	ScrapeRoleService       ScrapeRole = "service"
	ScrapeRoleNode          ScrapeRole = "node"
	ScrapeRoleEndpoints     ScrapeRole = "endpoints"
	ScrapeRoleEndpointSlice ScrapeRole = "endpointslice"
	ScrapeRoleIngress       ScrapeRole = "ingress"
)

// MonitoringTargetMetricsEndpoint configures generalized metrics collection endpoints.
type MonitoringTargetMetricsEndpoint struct {
	// Role defines the Kubernetes Service Discovery role. Defaults to pod.
	// +kubebuilder:default:=pod
	Role ScrapeRole `json:"role,omitempty"`

	// Scheme to use when scraping metrics (http or https). Defaults to http.
	// +kubebuilder:default:=http
	// +kubebuilder:validation:Enum=http;https
	Scheme string `json:"scheme,omitempty"`

	// MetricsPath to scrape. Defaults to /metrics.
	// +kubebuilder:default:="/metrics"
	MetricsPath string `json:"metricsPath,omitempty"`

	// ScrapeInterval defines the scrape frequency (e.g. 30s, 60s). Defaults to 60s.
	// +kubebuilder:default:="60s"
	ScrapeInterval string `json:"scrapeInterval,omitempty"`

	// ScrapeTimeout defines the scrape timeout (e.g. 10s). Defaults to 10s.
	// +kubebuilder:default:="10s"
	ScrapeTimeout string `json:"scrapeTimeout,omitempty"`

	// HonorTimestamps controls whether Prometheus honors timestamps in scraped data.
	// Defaults to true when unset.
	HonorTimestamps *bool `json:"honorTimestamps,omitempty"`

	// Params defines optional HTTP query parameters.
	Params map[string][]string `json:"params,omitempty"`

	// RelabelConfigs defines pre-scrape relabeling rules (target address/port rewriting).
	RelabelConfigs []MonitoringTargetRelabelConfig `json:"relabelConfigs,omitempty"`

	// MetricsRelabelings defines post-scrape metric filtering and label
	// transformations. The accepted actions are replace, keep, drop, labelmap,
	// labeldrop, labelkeep, lowercase, uppercase, keepequal and dropequal. An
	// omitted action is replace.
	MetricsRelabelings []MonitoringTargetMetricsRelabeling `json:"metricsRelabelings,omitempty"`

	// TLSConfig defines custom TLS settings, including CA certs and insecureSkipVerify.
	TLSConfig *MonitoringTargetTLSConfig `json:"tlsConfig,omitempty"`

	// Authorization defines the credential sent with each scrape, read from
	// credentialsFile.
	Authorization *MonitoringTargetAuthorization `json:"authorization,omitempty"`

	// StaticConfig lists targets by address instead of discovering them through
	// the Kubernetes API. When it is non-empty the endpoint is a static endpoint:
	// no service discovery is configured, `role` is ignored, and none of the
	// default relabelings that derive labels from discovery metadata are emitted.
	// `selectors`, `selector.matchLabels` and `selector.matchAnnotations` must not
	// be set. `relabelConfigs` is still applied, last, so a static target can still
	// have its `__address__` rewritten.
	StaticConfig []MonitoringTargetStaticConfig `json:"staticConfig,omitempty"`

	// Selectors narrows Kubernetes service discovery at the API-server level,
	// mirroring Prometheus' kubernetes_sd_config `selectors`. Each entry's `role`
	// must be compatible with the endpoint `role`: a role may select itself and
	// the object kinds it fans out to (for example `endpoints` may carry `pod`,
	// `service` and `endpoints` selectors), and Prometheus rejects duplicate roles
	// within one discovery config. Must not be set for static endpoints.
	Selectors []MonitoringTargetSelectorConfig `json:"selectors,omitempty"`

	// DefaultRelabelings controls whether the platform's own relabeling rules --
	// the cluster label, the role-derived target labels, and the namespace `keep`
	// that confines a namespaced MonitoringTarget to its own namespace -- are
	// emitted. Unset means true.
	//
	// Setting it to false suppresses the namespace `keep` as well, so the caller
	// becomes responsible for scoping; service discovery scoping is never
	// affected.
	DefaultRelabelings *bool `json:"defaultRelabelings,omitempty"`

	// EnableCompression controls whether Prometheus requests gzip-compressed
	// scrape responses. Defaults to false.
	//
	// Prometheus' own default is true, so set this to true when migrating a
	// legacy ConfigMap-based scrape job that relied on that default.
	EnableCompression *bool `json:"enableCompression,omitempty"`
}

// MonitoringTargetStaticConfig defines a group of statically addressed scrape
// targets, mirroring Prometheus' static_configs.
type MonitoringTargetStaticConfig struct {
	// Targets to scrape, as `host:port` strings.
	Targets []string `json:"targets,omitempty"`

	// Labels applied to every target in this group.
	Labels map[string]string `json:"labels,omitempty"`
}

// MonitoringTargetSelectorConfig restricts what Kubernetes service discovery
// returns, mirroring Prometheus' kubernetes_sd_config `selectors`. Unlike
// `spec.selector`, which filters after discovery via relabeling, these are
// pushed down to the API server.
type MonitoringTargetSelectorConfig struct {
	// Role of the objects this selector applies to. Required.
	// +kubebuilder:validation:Required
	Role ScrapeRole `json:"role"`

	// Label selector, for example `k8s-app=ais`.
	Label string `json:"label,omitempty"`

	// Field selector, for example `metadata.namespace=obs-system`.
	Field string `json:"field,omitempty"`
}

// MonitoringTargetRelabelConfig defines pre-scrape target relabeling rules.
type MonitoringTargetRelabelConfig struct {
	// SourceLabels selects values from existing metadata labels.
	SourceLabels []string `json:"sourceLabels,omitempty"`

	// Separator placed between concatenated source label values.
	Separator string `json:"separator,omitempty"`

	// Regex against which the concatenated values are matched.
	Regex string `json:"regex,omitempty"`

	// Modulus to take of the hash of concatenated values.
	Modulus uint64 `json:"modulus,omitempty"`

	// TargetLabel to which the resulting value is written in a replace action.
	TargetLabel string `json:"targetLabel,omitempty"`

	// Replacement value used if the regex matches.
	Replacement string `json:"replacement,omitempty"`

	// Action to perform: replace, keep, drop, hashmod, labelmap, labeldrop,
	// labelkeep, lowercase, uppercase, keepequal or dropequal. An omitted action
	// is replace.
	// +kubebuilder:validation:Enum=replace;keep;drop;hashmod;labelmap;labeldrop;labelkeep;lowercase;uppercase;keepequal;dropequal
	Action string `json:"action,omitempty"`
}

// MonitoringTargetTLSConfig defines TLS client configuration for scraping.
type MonitoringTargetTLSConfig struct {
	// Text of the CA cert.
	CA string `json:"ca,omitempty"`

	// Path to CA certificate file.
	CAFile string `json:"caFile,omitempty"`

	// Text of client certificate.
	Cert string `json:"cert,omitempty"`

	// Path to client certificate file.
	CertFile string `json:"certFile,omitempty"`

	// Path to client private key file.
	KeyFile string `json:"keyFile,omitempty"`

	// ServerName used to verify the target hostname.
	ServerName string `json:"serverName,omitempty"`

	// InsecureSkipVerify disables TLS certificate verification.
	InsecureSkipVerify bool `json:"insecureSkipVerify,omitempty"`
}

// MonitoringTargetAuthorization defines HTTP Authorization credentials.
type MonitoringTargetAuthorization struct {
	// Type of authorization (e.g. Bearer). Defaults to Bearer.
	// +kubebuilder:default:=Bearer
	Type string `json:"type,omitempty"`

	// Inline credentials are not supported and are rejected. Set credentialsFile
	// instead.
	// +kubebuilder:validation:MaxLength=0
	Credentials string `json:"credentials,omitempty"`

	// File path from which credentials will be read dynamically by Prometheus.
	CredentialsFile string `json:"credentialsFile,omitempty"`
}

// Defines the observed state of the `MonitoringTarget` object.
type MonitoringTargetStatus struct {
	// A list of conditions observed in the monitoring stack.
	Conditions []metav1.Condition `json:"conditions,omitempty"`
	// ClusterStatuses is a list of each cluster and the conditions observed in
	// the Monitoring stack for that cluster.
	// +kubebuilder:validation:Optional
	ClusterStatuses []ClusterStatus `json:"clusterStatuses,omitempty"`
}

// ClusterStatus is a list of conditions affecting a specific cluster.
type ClusterStatus struct {
	Cluster    string             `json:"cluster"`
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:storageversion
// +kubebuilder:validation:XValidation:rule="self.metadata.name.size() <= 63",message="MonitoringTarget name must be 63 characters or less"
// +kubebuilder:validation:XValidation:rule="!self.metadata.name.contains('.')",message="MonitoringTarget name must not contain dots"

// +gdcloud:manifest:relevant=true,oc=mon,component=monitoring,entities="targets"
// +gdcloud:manifest:verbs=create;delete;describe;list;update
// +gdcloud:manifest:rbac="create,describe,list:monitoringtarget-pa-creator"
// +gdcloud:manifest:rbac="delete,update,describe,list:monitoringtarget-editor,monitoringtarget-pa-editor"
// +gdcloud:manifest:rbac="describe,list:monitoringtarget-viewer,monitoringtarget-pa-viewer"
// Defines the Schema for the monitoring targets API.
// +genclient
type MonitoringTarget struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   MonitoringTargetSpec   `json:"spec,omitempty"`
	Status MonitoringTargetStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:storageversion

// Contains a list of monitoring targets.
type MonitoringTargetList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []MonitoringTarget `json:"items"`
}

func init() {
	SchemeBuilder.Register(&MonitoringTarget{}, &MonitoringTargetList{})
}
