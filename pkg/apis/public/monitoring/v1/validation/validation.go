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

// Package validation holds the MonitoringTarget `metricsEndpoint` validation
// rules that are shared by every enforcement point: the admission webhook, the
// two reconcilers (`monitoringtarget` and `mtincluster`) and the build-time
// helmvalidator.
//
// It lives next to the API types rather than under `oc/mon/subs/admin/internal/`
// because Go's `internal/` rule would put it out of reach of the helmvalidator,
// which lives under `build/tools/`.
package validation

import (
	"fmt"
	"regexp"
	"sort"
	"strings"

	"github.com/prometheus/common/model"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/util/validation/field"

	monv1 "github.com/googlecloudplatform/google-distributed-cloud-apis/pkg/apis/public/monitoring/v1"
)

// Finding is one rule violation. Err is fully formed -- constructor, path, bad
// value and detail are already chosen -- so each caller only has to decide how
// to render it. Slug is a stable identifier for callers that need to classify
// violations without parsing messages; the helmvalidator uses it as the
// violation type.
type Finding struct {
	Slug string
	Err  *field.Error
}

// Rule slugs. These are part of the helmvalidator's output and must stay
// stable.
const (
	slugPodMetricsEndpointsConflict = "podmetricsendpoints-conflict"
	slugInlineCredentials           = "inline-credentials"
	slugMissingSelectorRole         = "missing-selector-role"
	slugInvalidSelectorRole         = "invalid-selector-role"
	slugDuplicateSelectorRole       = "duplicate-selector-role"
	slugInvalidSelectorField        = "invalid-selector-field"
	slugInvalidSelectorLabel        = "invalid-selector-label"
	slugSchemeTLSConflict           = "scheme-tls-conflict"
	slugSelectorWithStaticConfig    = "selector-with-static-config"
	slugMTLSTargetMismatch          = "mtls-target-mismatch"
	slugInvalidRole                 = "invalid-role"
	slugInvalidScheme               = "invalid-scheme"
	slugInvalidAuthorizationType    = "invalid-authorization-type"
	slugInvalidTLSConfig            = "invalid-tls-config"
	slugInvalidStaticLabel          = "invalid-static-label"
	slugMTLSTLSConfigConflict       = "mtls-tlsconfig-conflict"
	slugMissingAuthCredentials      = "missing-authorization-credentials"
	slugInvalidStaticTarget         = "invalid-static-target"
	slugMTLSSchemeConflict          = "mtls-scheme-conflict"
	slugInvalidDuration             = "invalid-duration"
	slugInvalidTimeoutIntervalRatio = "invalid-timeout-interval-ratio"
	slugInvalidPath                 = "invalid-path"
	slugInvalidRelabelAction        = "invalid-relabel-action"
	slugMissingTargetLabel          = "missing-target-label"
	slugInvalidHashmodModulus       = "invalid-hashmod-modulus"
	slugInvalidRegex                = "invalid-regex"
	slugDisallowedRelabelField      = "disallowed-relabel-field"
	slugInvalidSourceLabel          = "invalid-source-label"
	slugInvalidTargetLabel          = "invalid-target-label"
)

// allowedSelectorRoles maps a scrape role to the selector roles Prometheus
// accepts alongside it, mirroring the switch in
// vendor/github.com/prometheus/prometheus/discovery/kubernetes/kubernetes.go.
// A role may select itself and the object kinds it fans out to.
var allowedSelectorRoles = map[monv1.ScrapeRole]map[monv1.ScrapeRole]bool{
	monv1.ScrapeRolePod:     {monv1.ScrapeRolePod: true},
	monv1.ScrapeRoleService: {monv1.ScrapeRoleService: true},
	monv1.ScrapeRoleNode:    {monv1.ScrapeRoleNode: true},
	monv1.ScrapeRoleIngress: {monv1.ScrapeRoleIngress: true},
	monv1.ScrapeRoleEndpoints: {
		monv1.ScrapeRolePod:       true,
		monv1.ScrapeRoleService:   true,
		monv1.ScrapeRoleEndpoints: true,
	},
	monv1.ScrapeRoleEndpointSlice: {
		monv1.ScrapeRolePod:           true,
		monv1.ScrapeRoleService:       true,
		monv1.ScrapeRoleEndpointSlice: true,
	},
}

// EffectiveScrapeRole returns the scrape role the reconciler will actually use.
//
// It exists because `role` carries a CRD default of `pod`: the webhook observes
// the defaulted value while the helmvalidator reads raw chart YAML and observes
// the empty string. Every consumer must normalize identically or the two
// enforcement points disagree on objects that omit the field. Nil-safe.
func EffectiveScrapeRole(mt *monv1.MonitoringTarget) monv1.ScrapeRole {
	if mt == nil || mt.Spec.MetricsEndpoint == nil || mt.Spec.MetricsEndpoint.Role == "" {
		return monv1.ScrapeRolePod
	}
	return mt.Spec.MetricsEndpoint.Role
}

// IsMetricsEndpointStatic reports whether the object's metricsEndpoint lists
// targets statically, in which case no service discovery is configured and none
// of the discovery-derived relabelings apply. Nil-safe.
//
// This is deliberately unrelated to the legacy `podMetricsEndpoints.ipAddresses`
// static path, which keeps its own predicate in the reconciler.
func IsMetricsEndpointStatic(mt *monv1.MonitoringTarget) bool {
	return mt != nil && mt.Spec.MetricsEndpoint != nil && len(mt.Spec.MetricsEndpoint.StaticConfig) > 0
}

// The schemes `metricsEndpoint.scheme` accepts. http is the CRD default.
const (
	schemeHTTP  = "http"
	schemeHTTPS = "https"
)

// effectiveScheme normalizes the CRD-defaulted `scheme` field for the same
// reason EffectiveScrapeRole normalizes `role`. Nil-safe.
func effectiveScheme(me *monv1.MonitoringTargetMetricsEndpoint) string {
	if me == nil || me.Scheme == "" {
		return schemeHTTP
	}
	return me.Scheme
}

// options carries the caller-declared facts about mt that the rules cannot
// infer from the object itself.
type options struct {
	// rawChartInput reports that mt was parsed straight from chart YAML.
	rawChartInput bool
}

// Option declares something about the origin of the object being validated.
type Option func(*options)

// WithRawChartInput declares that the object was parsed from chart YAML which
// has never been through the API server, so none of the CRD defaults have been
// applied to it.
//
// It exists because emptiness means two different things on the two kinds of
// input. In a cluster, `podMetricsEndpoints.port.value` is 80 on every object
// whether or not the author wrote it, so its presence carries no information
// and the rules must ignore it. In chart YAML it is zero unless the author
// typed it, so its presence is a genuine mistake worth reporting. Only the
// build-time helmvalidator may pass this; the admission webhook and both
// reconcilers see defaulted objects and must not.
func WithRawChartInput() Option {
	return func(o *options) { o.rawChartInput = true }
}

// ValidateMetricsEndpoint returns every rule violation on mt, in rule order, or
// nil if there are none. Objects that do not use `metricsEndpoint` are never
// examined, so no existing MonitoringTarget can be affected by these rules.
func ValidateMetricsEndpoint(mt *monv1.MonitoringTarget, opts ...Option) []Finding {
	if mt == nil || mt.Spec.MetricsEndpoint == nil {
		return nil
	}
	var o options
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	me := mt.Spec.MetricsEndpoint
	fp := field.NewPath("spec")

	var findings []Finding
	findings = append(findings, validatePodMetricsEndpointsConflict(mt, fp, o)...)
	findings = append(findings, validateAuthorization(me, fp)...)
	findings = append(findings, validateAuthorizationCredentials(me, fp)...)
	findings = append(findings, validateRoleAndScheme(me, fp)...)
	findings = append(findings, validateTLSConfig(me, fp)...)
	findings = append(findings, validateStaticLabels(me, fp)...)
	findings = append(findings, validateStaticTargets(me, fp)...)
	findings = append(findings, validateMTLSTLSConfig(mt, fp)...)
	findings = append(findings, validateMTLSScheme(mt, fp, o)...)
	findings = append(findings, validateSelectors(mt, fp)...)
	findings = append(findings, validateSchemeTLS(me, fp)...)
	findings = append(findings, validateStaticConfigSelector(mt, fp)...)
	findings = append(findings, validateMTLSTarget(mt)...)
	findings = append(findings, validateScrapeDurations(me, fp)...)
	findings = append(findings, validateMetricsPath(me, fp)...)
	findings = append(findings, validateRelabelConfigs(me, fp)...)
	findings = append(findings, validateMetricsRelabelings(me, fp)...)
	return findings
}

// validatePodMetricsEndpointsConflict enforces that the legacy
// podMetricsEndpoints fields a user could actually have configured are not
// combined with metricsEndpoint, because metricsEndpoint takes precedence and
// they would be silently ignored.
//
// By default only fields with no CRD default are examined, and emptiness is
// always tested with len() rather than nil. The API server materializes
// `port.value`, `path.value`, `scheme.value`, `scrapeInterval` and
// `scrapeTimeout` on every object, Go's `omitempty` is inert on struct kinds so
// the key is always on the wire, and v1alpha1 conversion allocates `params` and
// `metricsRelabelings` unconditionally. Comparing the struct against its zero
// value, or testing those five fields, would reject every metricsEndpoint
// object in existence.
//
// WithRawChartInput lifts exactly that restriction, and nothing else. On chart
// YAML none of those five fields has been defaulted, so a value in one of them
// is something the author typed and is just as silently ignored as the eight
// below. Together the two sets cover every leaf field of podMetricsEndpoints,
// which is what lets the helmvalidator delegate here instead of keeping its own
// whole-struct comparison: same coverage, one violation per mistake, and the
// message names the offending field.
func validatePodMetricsEndpointsConflict(mt *monv1.MonitoringTarget, fp *field.Path, o options) []Finding {
	const detail = "may not be set when spec.metricsEndpoint is set"
	pme := mt.Spec.PodMetricsEndpoints
	base := fp.Child("podMetricsEndpoints")

	type check struct {
		set  bool
		path *field.Path
	}

	populated := []check{
		{len(pme.IPAddresses) > 0, base.Child("ipAddresses")},
		{pme.TLSConfig != nil, base.Child("tlsConfig")},
		{pme.AuthCredential != "", base.Child("authCredential")},
		{len(pme.Params) > 0, base.Child("params")},
		{len(pme.MetricsRelabelings) > 0, base.Child("metricsRelabelings")},
		{pme.Port.Annotation != "", base.Child("port", "annotation")},
		{pme.Path.Annotation != "", base.Child("path", "annotation")},
		{pme.Scheme.Annotation != "", base.Child("scheme", "annotation")},
	}

	if o.rawChartInput {
		populated = append(populated,
			check{pme.Port.Value != 0, base.Child("port", "value")},
			check{pme.Path.Value != "", base.Child("path", "value")},
			check{pme.Scheme.Value != "", base.Child("scheme", "value")},
			check{pme.ScrapeInterval != "", base.Child("scrapeInterval")},
			check{pme.ScrapeTimeout != "", base.Child("scrapeTimeout")},
		)
	}

	var findings []Finding
	for _, f := range populated {
		if f.set {
			findings = append(findings, Finding{
				Slug: slugPodMetricsEndpointsConflict,
				Err:  field.Forbidden(f.path, detail),
			})
		}
	}
	return findings
}

// validateAuthorization rejects inline credentials, which never reach the
// target. The reconciler wraps the credential in a prometheus Secret, whose
// marshaller emits the literal string "<secret>", so the scrape would fail 401
// with a confusing message. credentialsFile is read by Prometheus at scrape
// time and works.
//
// It also rejects the type "basic", in any case, which Prometheus refuses when
// it loads the configuration; basic authentication has its own block there.
func validateAuthorization(me *monv1.MonitoringTargetMetricsEndpoint, fp *field.Path) []Finding {
	if me.Authorization == nil {
		return nil
	}
	base := fp.Child("metricsEndpoint", "authorization")
	var findings []Finding
	if me.Authorization.Credentials != "" {
		findings = append(findings, Finding{
			Slug: slugInlineCredentials,
			Err: field.Forbidden(
				base.Child("credentials"),
				"inline credentials are not supported; use spec.metricsEndpoint.authorization.credentialsFile"),
		})
	}
	if strings.EqualFold(strings.TrimSpace(me.Authorization.Type), "basic") {
		findings = append(findings, Finding{
			Slug: slugInvalidAuthorizationType,
			Err:  field.Invalid(base.Child("type"), me.Authorization.Type, "basic is not supported as an authorization type"),
		})
	}
	return findings
}

// validateSelectors checks each metricsEndpoint selector: the role is set, is
// permitted for the scrape role and is not repeated, and the field and label
// selectors parse.
//
// Prometheus validates all of this itself, but only when it loads the rendered
// configuration -- and a config load is all-or-nothing, so one bad pairing would
// stall every subsequent scrape-config change on that Prometheus, not just its
// own job. Rejecting the object is what keeps the blast radius at one object.
func validateSelectors(mt *monv1.MonitoringTarget, fp *field.Path) []Finding {
	me := mt.Spec.MetricsEndpoint
	if len(me.Selectors) == 0 {
		return nil
	}

	role := EffectiveScrapeRole(mt)
	// An unknown scrape role is reported once by validateRoleAndScheme. Checking
	// each selector against it would only repeat that error per selector.
	allowed, knownRole := allowedSelectorRoles[role]
	seen := make(map[monv1.ScrapeRole]bool, len(me.Selectors))
	base := fp.Child("metricsEndpoint", "selectors")

	var findings []Finding
	for i, sel := range me.Selectors {
		rolePath := base.Index(i).Child("role")
		switch {
		case sel.Role == "":
			// The CRD schema already marks the key required, so this only
			// fires on a present-but-empty value; the message beats the raw enum
			// violation.
			findings = append(findings, Finding{
				Slug: slugMissingSelectorRole,
				Err:  field.Required(rolePath, "must be one of pod, service, node, endpoints, endpointslice, ingress"),
			})
		case knownRole && !allowed[sel.Role]:
			// Matched against the normalized scrape role, never the raw field,
			// which is CRD-defaulted.
			findings = append(findings, Finding{
				Slug: slugInvalidSelectorRole,
				Err: field.Invalid(rolePath, string(sel.Role),
					fmt.Sprintf("selector role is not permitted for scrape role %q", role)),
			})
		case seen[sel.Role]:
			// Prometheus rejects repeated roles within one discovery config.
			findings = append(findings, Finding{
				Slug: slugDuplicateSelectorRole,
				Err:  field.Duplicate(rolePath, string(sel.Role)),
			})
		default:
			seen[sel.Role] = true
		}

		// The selector syntax checks run regardless of the role verdict: a user
		// fixing one mistake should see the others in the same round trip.
		if sel.Field != "" {
			if _, err := fields.ParseSelector(sel.Field); err != nil {
				findings = append(findings, Finding{
					Slug: slugInvalidSelectorField,
					Err:  field.Invalid(base.Index(i).Child("field"), sel.Field, err.Error()),
				})
			}
		}
		if sel.Label != "" {
			if _, err := labels.Parse(sel.Label); err != nil {
				findings = append(findings, Finding{
					Slug: slugInvalidSelectorLabel,
					Err:  field.Invalid(base.Index(i).Child("label"), sel.Label, err.Error()),
				})
			}
		}
	}
	return findings
}

// validateSchemeTLS rejects a tlsConfig combined with the http scheme, because
// a tlsConfig is only used over https. An omitted scheme counts as http,
// because that is the CRD default.
func validateSchemeTLS(me *monv1.MonitoringTargetMetricsEndpoint, fp *field.Path) []Finding {
	if me.TLSConfig != nil && effectiveScheme(me) == schemeHTTP {
		return []Finding{{
			Slug: slugSchemeTLSConflict,
			Err: field.Invalid(fp.Child("metricsEndpoint", "scheme"), schemeHTTP,
				"must be https when spec.metricsEndpoint.tlsConfig is set"),
		}}
	}
	return nil
}

// validateStaticConfigSelector rejects selectors on a static target.
// matchLabels and matchAnnotations become relabel `keep` rules over Kubernetes
// discovery metadata, which static targets do not have; keeping them would drop
// every target silently. metricsEndpoint.selectors configure service discovery,
// which a static target does not use, so they would be ignored silently.
//
// matchClusters is deliberately not covered: it is fleet routing consumed by the
// mtincluster reconciler and never becomes a relabel rule.
func validateStaticConfigSelector(mt *monv1.MonitoringTarget, fp *field.Path) []Finding {
	if !IsMetricsEndpointStatic(mt) {
		return nil
	}
	var findings []Finding
	if len(mt.Spec.Selector.MatchLabels) > 0 || len(mt.Spec.Selector.MatchAnnotations) > 0 {
		findings = append(findings, Finding{
			Slug: slugSelectorWithStaticConfig,
			Err: field.Forbidden(fp.Child("selector"),
				"matchLabels and matchAnnotations may not be set when spec.metricsEndpoint.staticConfig is set; static targets carry no Kubernetes metadata to select on"),
		})
	}
	if len(mt.Spec.MetricsEndpoint.Selectors) > 0 {
		findings = append(findings, Finding{
			Slug: slugSelectorWithStaticConfig,
			Err: field.Forbidden(fp.Child("metricsEndpoint", "selectors"),
				"may not be set when spec.metricsEndpoint.staticConfig is set; static targets do not use service discovery"),
		})
	}
	return findings
}

// validateMTLSTarget rejects the managed mTLS label on static and node-role
// targets. Managed mTLS verifies the target against a certificate issued for
// its in-cluster name in the object's namespace. A static target such as a
// switch or a VM, and the kubelet behind the node role, cannot present that
// certificate, so every scrape would fail TLS verification.
func validateMTLSTarget(mt *monv1.MonitoringTarget) []Finding {
	if mt.Labels[monv1.EnableMTLSLabel] != "true" {
		return nil
	}
	if !IsMetricsEndpointStatic(mt) && EffectiveScrapeRole(mt) != monv1.ScrapeRoleNode {
		return nil
	}
	return []Finding{{
		Slug: slugMTLSTargetMismatch,
		Err: field.Forbidden(field.NewPath("metadata", "labels").Key(monv1.EnableMTLSLabel),
			"managed mTLS is not supported for spec.metricsEndpoint.staticConfig or role node; configure spec.metricsEndpoint.tlsConfig instead"),
	}}
}

// The CRD defaults for `scrapeInterval` and `scrapeTimeout`. Chart YAML carries
// neither, so an omitted value is resolved to the default before comparing.
const (
	defaultScrapeInterval = "60s"
	defaultScrapeTimeout  = "10s"
)

// validateScrapeDurations checks that both durations parse with the Prometheus
// parser, are greater than zero and that the timeout does not exceed the
// interval.
//
// Zero needs its own check: model.ParseDuration accepts "0", and the renderer
// then omits the zero value, so Prometheus would fall back to its global
// default and could end up with a timeout longer than the interval, which
// fails the whole configuration load.
func validateScrapeDurations(me *monv1.MonitoringTargetMetricsEndpoint, fp *field.Path) []Finding {
	base := fp.Child("metricsEndpoint")
	parse := func(name, value, def string) (model.Duration, bool, []Finding) {
		if value == "" {
			value = def
		}
		d, err := model.ParseDuration(value)
		if err != nil {
			return 0, false, []Finding{{
				Slug: slugInvalidDuration,
				Err:  field.Invalid(base.Child(name), value, err.Error()),
			}}
		}
		if d <= 0 {
			return 0, false, []Finding{{
				Slug: slugInvalidDuration,
				Err:  field.Invalid(base.Child(name), value, "must be greater than zero"),
			}}
		}
		return d, true, nil
	}

	interval, intervalOK, findings := parse("scrapeInterval", me.ScrapeInterval, defaultScrapeInterval)
	timeout, timeoutOK, timeoutFindings := parse("scrapeTimeout", me.ScrapeTimeout, defaultScrapeTimeout)
	findings = append(findings, timeoutFindings...)
	if intervalOK && timeoutOK && timeout > interval {
		findings = append(findings, Finding{
			Slug: slugInvalidTimeoutIntervalRatio,
			Err: field.Invalid(base.Child("scrapeTimeout"), timeout.String(),
				fmt.Sprintf("must be less than or equal to spec.metricsEndpoint.scrapeInterval (%s)", interval)),
		})
	}
	return findings
}

// validateMetricsPath checks that a set metricsPath is absolute. Prometheus
// joins it to the target address as is, so a relative path produces a
// malformed URL on every scrape.
func validateMetricsPath(me *monv1.MonitoringTargetMetricsEndpoint, fp *field.Path) []Finding {
	if me.MetricsPath == "" || strings.HasPrefix(me.MetricsPath, "/") {
		return nil
	}
	return []Finding{{
		Slug: slugInvalidPath,
		Err:  field.Invalid(fp.Child("metricsEndpoint", "metricsPath"), me.MetricsPath, "must start with '/'"),
	}}
}

// Prometheus relabel actions, spelled as Prometheus' own Action type spells
// them.
const (
	actionReplace   = "replace"
	actionKeep      = "keep"
	actionDrop      = "drop"
	actionHashmod   = "hashmod"
	actionLabelmap  = "labelmap"
	actionLabeldrop = "labeldrop"
	actionLabelkeep = "labelkeep"
	actionLowercase = "lowercase"
	actionUppercase = "uppercase"
	actionKeepequal = "keepequal"
	actionDropequal = "dropequal"
)

// metricsRelabelActions are the actions accepted in metricsRelabelings.
// hashmod is excluded because it only makes sense for target sharding, and
// the metric relabeling type has no modulus field.
var metricsRelabelActions = map[string]bool{
	actionReplace:   true,
	actionKeep:      true,
	actionDrop:      true,
	actionLabelmap:  true,
	actionLabeldrop: true,
	actionLabelkeep: true,
	actionLowercase: true,
	actionUppercase: true,
	actionKeepequal: true,
	actionDropequal: true,
}

// relabelConfigActions are the actions accepted in relabelConfigs.
var relabelConfigActions = func() map[string]bool {
	m := map[string]bool{actionHashmod: true}
	for a := range metricsRelabelActions {
		m[a] = true
	}
	return m
}()

// targetLabelActions are the actions for which Prometheus requires
// target_label.
var targetLabelActions = map[string]bool{
	actionReplace:   true,
	actionLowercase: true,
	actionUppercase: true,
	actionKeepequal: true,
	actionDropequal: true,
	actionHashmod:   true,
}

// relabelRule is the subset of a relabeling that the rules inspect. It lets
// relabelConfigs and metricsRelabelings, which are different types, share one
// implementation.
type relabelRule struct {
	action       string
	sourceLabels []string
	separator    string
	targetLabel  string
	regex        string
	modulus      uint64
	replacement  string
}

// validateRelabelConfigs checks spec.metricsEndpoint.relabelConfigs.
func validateRelabelConfigs(me *monv1.MonitoringTargetMetricsEndpoint, fp *field.Path) []Finding {
	base := fp.Child("metricsEndpoint", "relabelConfigs")
	var findings []Finding
	for i, rc := range me.RelabelConfigs {
		r := relabelRule{
			action:       rc.Action,
			sourceLabels: rc.SourceLabels,
			separator:    rc.Separator,
			targetLabel:  rc.TargetLabel,
			regex:        rc.Regex,
			modulus:      rc.Modulus,
			replacement:  rc.Replacement,
		}
		findings = append(findings, validateRelabelRule(r, relabelConfigActions, base.Index(i))...)
	}
	return findings
}

// validateMetricsRelabelings checks spec.metricsEndpoint.metricsRelabelings.
func validateMetricsRelabelings(me *monv1.MonitoringTargetMetricsEndpoint, fp *field.Path) []Finding {
	base := fp.Child("metricsEndpoint", "metricsRelabelings")
	var findings []Finding
	for i, mr := range me.MetricsRelabelings {
		r := relabelRule{
			action:       mr.Action,
			sourceLabels: mr.SourceLabels,
			separator:    mr.Separator,
			targetLabel:  mr.TargetLabel,
			regex:        mr.Regex,
			replacement:  mr.Replacement,
		}
		findings = append(findings, validateRelabelRule(r, metricsRelabelActions, base.Index(i))...)
	}
	return findings
}

// validateRelabelRule rejects one relabeling that Prometheus would reject when
// it loads the configuration. As with the selector rules, a rejected load is
// all-or-nothing, so a single bad rule would stall every later scrape-config
// change on that Prometheus.
//
// An omitted action is checked as replace, because Prometheus applies replace
// when the action key is absent.
func validateRelabelRule(r relabelRule, allowed map[string]bool, p *field.Path) []Finding {
	action := r.action
	if action == "" {
		action = actionReplace
	}

	var findings []Finding
	switch {
	case !allowed[action]:
		// The action-specific requirements below are meaningless for an
		// action that is not accepted here, so they are not reported.
		findings = append(findings, Finding{
			Slug: slugInvalidRelabelAction,
			Err:  field.NotSupported(p.Child("action"), r.action, sortedKeys(allowed)),
		})
	case targetLabelActions[action] && r.targetLabel == "":
		findings = append(findings, Finding{
			Slug: slugMissingTargetLabel,
			Err:  field.Required(p.Child("targetLabel"), fmt.Sprintf("must be set for the %s action", action)),
		})
	}
	if allowed[action] && action == actionHashmod && r.modulus == 0 {
		findings = append(findings, Finding{
			Slug: slugInvalidHashmodModulus,
			Err:  field.Required(p.Child("modulus"), "must be greater than zero for the hashmod action"),
		})
	}
	if allowed[action] {
		findings = append(findings, disallowedRelabelFields(r, action, p)...)
		findings = append(findings, invalidRelabelLabels(r, action, p)...)
	}
	if r.regex != "" {
		// Compiled the way Prometheus compiles it, anchored, so that exactly
		// the expressions Prometheus accepts are accepted here.
		if _, err := regexp.Compile("^(?:" + r.regex + ")$"); err != nil {
			findings = append(findings, Finding{
				Slug: slugInvalidRegex,
				Err:  field.Invalid(p.Child("regex"), r.regex, err.Error()),
			})
		}
	}
	return findings
}

// The values Prometheus fills in for an omitted separator and replacement.
// Setting either explicitly to its default is the same as omitting it.
const (
	defaultSeparator   = ";"
	defaultReplacement = "$1"
)

// disallowedRelabelFields rejects the fields Prometheus refuses for an action
// when it loads the configuration: keepequal and dropequal take only source
// labels and a target label, lowercase and uppercase take no replacement, and
// labeldrop and labelkeep take only a regex.
func disallowedRelabelFields(r relabelRule, action string, p *field.Path) []Finding {
	forbid := func(name, detail string) Finding {
		return Finding{
			Slug: slugDisallowedRelabelField,
			Err:  field.Forbidden(p.Child(name), fmt.Sprintf("may not be set for the %s action%s", action, detail)),
		}
	}
	setSeparator := r.separator != "" && r.separator != defaultSeparator
	setReplacement := r.replacement != "" && r.replacement != defaultReplacement

	var findings []Finding
	switch action {
	case actionKeepequal, actionDropequal:
		if r.regex != "" {
			findings = append(findings, forbid("regex", ", not even as (.*)"))
		}
		if r.modulus != 0 {
			findings = append(findings, forbid("modulus", ""))
		}
		if setSeparator {
			findings = append(findings, forbid("separator", ""))
		}
		if setReplacement {
			findings = append(findings, forbid("replacement", ""))
		}
	case actionLowercase, actionUppercase:
		if setReplacement {
			findings = append(findings, forbid("replacement", ""))
		}
	case actionLabeldrop, actionLabelkeep:
		if len(r.sourceLabels) > 0 {
			findings = append(findings, forbid("sourceLabels", ""))
		}
		if r.targetLabel != "" {
			findings = append(findings, forbid("targetLabel", ""))
		}
		if r.modulus != 0 {
			findings = append(findings, forbid("modulus", ""))
		}
		if setSeparator {
			findings = append(findings, forbid("separator", ""))
		}
		if setReplacement {
			findings = append(findings, forbid("replacement", ""))
		}
	}
	return findings
}

// relabelTarget is the pattern Prometheus requires of a target label that may
// reference regex capture groups, such as $1 or ${name}. It is copied from the
// vendored relabel package, which does not export it.
var relabelTarget = regexp.MustCompile(`^(?:(?:[a-zA-Z_]|\$(?:\{\w+\}|\w+))+\w*)+$`)

// invalidRelabelLabels rejects the label names Prometheus refuses when it loads
// the configuration. Every source label must be a valid label name. The target
// label of replace, lowercase, uppercase, keepequal and dropequal must be a
// label name that may reference capture groups, and that of hashmod a plain
// label name. A labelmap replacement must also be a label name that may
// reference capture groups; an omitted one defaults to $1, which is valid.
//
// Source labels are not checked for labeldrop and labelkeep, which reject
// source labels altogether.
func invalidRelabelLabels(r relabelRule, action string, p *field.Path) []Finding {
	var findings []Finding
	if action != actionLabeldrop && action != actionLabelkeep {
		for j, sl := range r.sourceLabels {
			if !model.LabelName(sl).IsValidLegacy() {
				findings = append(findings, Finding{
					Slug: slugInvalidSourceLabel,
					Err: field.Invalid(p.Child("sourceLabels").Index(j), sl,
						"must be a valid Prometheus label name: letters, digits and underscores, not starting with a digit"),
				})
			}
		}
	}
	const templated = "must be a Prometheus label name, which may reference capture groups such as $1 or ${1}"
	switch action {
	case actionReplace, actionLowercase, actionUppercase, actionKeepequal, actionDropequal:
		if r.targetLabel != "" && !relabelTarget.MatchString(r.targetLabel) {
			findings = append(findings, Finding{
				Slug: slugInvalidTargetLabel,
				Err:  field.Invalid(p.Child("targetLabel"), r.targetLabel, templated),
			})
		}
	case actionHashmod:
		if r.targetLabel != "" && !model.LabelName(r.targetLabel).IsValidLegacy() {
			findings = append(findings, Finding{
				Slug: slugInvalidTargetLabel,
				Err: field.Invalid(p.Child("targetLabel"), r.targetLabel,
					"must be a valid Prometheus label name for the hashmod action, without capture group references"),
			})
		}
	case actionLabelmap:
		if r.replacement != "" && !relabelTarget.MatchString(r.replacement) {
			findings = append(findings, Finding{
				Slug: slugInvalidTargetLabel,
				Err:  field.Invalid(p.Child("replacement"), r.replacement, templated),
			})
		}
	}
	return findings
}

// sortedKeys returns the keys of m in sorted order, for stable messages.
func sortedKeys(m map[string]bool) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// ToAggregate renders findings as a single error, or nil if there are none.
//
// It uses apimachinery's own aggregator so that a reconciler status message and
// an admission rejection for the same object read identically.
func ToAggregate(findings []Finding) error {
	if len(findings) == 0 {
		return nil
	}
	errs := make(field.ErrorList, 0, len(findings))
	for _, f := range findings {
		errs = append(errs, f.Err)
	}
	return errs.ToAggregate()
}

// validateRoleAndScheme rejects a role or scheme outside the values the CRD
// schema allows. In a cluster the schema rejects them first; this covers chart
// YAML and other callers whose objects have not been through the API server.
func validateRoleAndScheme(me *monv1.MonitoringTargetMetricsEndpoint, fp *field.Path) []Finding {
	var findings []Finding
	if me.Role != "" {
		if _, ok := allowedSelectorRoles[me.Role]; !ok {
			roles := make([]string, 0, len(allowedSelectorRoles))
			for r := range allowedSelectorRoles {
				roles = append(roles, string(r))
			}
			sort.Strings(roles)
			findings = append(findings, Finding{
				Slug: slugInvalidRole,
				Err:  field.NotSupported(fp.Child("metricsEndpoint", "role"), string(me.Role), roles),
			})
		}
	}
	if me.Scheme != "" && me.Scheme != schemeHTTP && me.Scheme != schemeHTTPS {
		findings = append(findings, Finding{
			Slug: slugInvalidScheme,
			Err:  field.NotSupported(fp.Child("metricsEndpoint", "scheme"), me.Scheme, []string{schemeHTTP, schemeHTTPS}),
		})
	}
	return findings
}

// validateTLSConfig rejects the tlsConfig combinations Prometheus refuses when
// it loads the configuration: an inline value and a file for the same CA or
// client certificate, and a client certificate without its key or the reverse.
func validateTLSConfig(me *monv1.MonitoringTargetMetricsEndpoint, fp *field.Path) []Finding {
	tls := me.TLSConfig
	if tls == nil {
		return nil
	}
	base := fp.Child("metricsEndpoint", "tlsConfig")
	var findings []Finding
	if tls.CA != "" && tls.CAFile != "" {
		findings = append(findings, Finding{
			Slug: slugInvalidTLSConfig,
			Err:  field.Forbidden(base.Child("caFile"), "may not be set together with ca"),
		})
	}
	if tls.Cert != "" && tls.CertFile != "" {
		findings = append(findings, Finding{
			Slug: slugInvalidTLSConfig,
			Err:  field.Forbidden(base.Child("certFile"), "may not be set together with cert"),
		})
	}
	hasCert := tls.Cert != "" || tls.CertFile != ""
	hasKey := tls.KeyFile != ""
	switch {
	case hasCert && !hasKey:
		findings = append(findings, Finding{
			Slug: slugInvalidTLSConfig,
			Err:  field.Required(base.Child("keyFile"), "must be set when cert or certFile is set"),
		})
	case hasKey && !hasCert:
		findings = append(findings, Finding{
			Slug: slugInvalidTLSConfig,
			Err:  field.Required(base.Child("certFile"), "cert or certFile must be set when keyFile is set"),
		})
	}
	return findings
}

// validateStaticLabels rejects static target label names that Prometheus
// cannot load, such as Kubernetes-style keys containing dots, dashes or
// slashes. Keys are checked in sorted order so that findings are stable.
func validateStaticLabels(me *monv1.MonitoringTargetMetricsEndpoint, fp *field.Path) []Finding {
	base := fp.Child("metricsEndpoint", "staticConfig")
	var findings []Finding
	for i, entry := range me.StaticConfig {
		keys := make([]string, 0, len(entry.Labels))
		for k := range entry.Labels {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			if !model.LabelName(k).IsValidLegacy() {
				findings = append(findings, Finding{
					Slug: slugInvalidStaticLabel,
					Err: field.Invalid(base.Index(i).Child("labels").Key(k), k,
						"must be a valid Prometheus label name: letters, digits and underscores, not starting with a digit"),
				})
			}
		}
	}
	return findings
}

// validateMTLSTLSConfig rejects a tlsConfig on a target that also asks for
// managed mTLS. Managed mTLS supplies its own TLS settings and takes
// precedence, so the tlsConfig would be ignored without a word.
func validateMTLSTLSConfig(mt *monv1.MonitoringTarget, fp *field.Path) []Finding {
	if mt.Labels[monv1.EnableMTLSLabel] != "true" || mt.Spec.MetricsEndpoint.TLSConfig == nil {
		return nil
	}
	return []Finding{{
		Slug: slugMTLSTLSConfigConflict,
		Err: field.Forbidden(fp.Child("metricsEndpoint", "tlsConfig"),
			"may not be set together with the monitoring.gdc.goog/enable-mtls label; managed mTLS supplies its own TLS settings"),
	}}
}

// validateAuthorizationCredentials requires credentialsFile on an
// authorization block. Inline credentials are rejected separately, so without
// a file Prometheus would send an empty bearer token on every scrape.
func validateAuthorizationCredentials(me *monv1.MonitoringTargetMetricsEndpoint, fp *field.Path) []Finding {
	if me.Authorization == nil || me.Authorization.Credentials != "" || strings.TrimSpace(me.Authorization.CredentialsFile) != "" {
		return nil
	}
	return []Finding{{
		Slug: slugMissingAuthCredentials,
		Err: field.Required(fp.Child("metricsEndpoint", "authorization", "credentialsFile"),
			"must be set when authorization is set; without it every scrape sends an empty credential"),
	}}
}

// validateStaticTargets rejects static target addresses that are empty or
// contain a slash. A target is a host:port address; Prometheus refuses to load
// a configuration whose static target carries a scheme or a path, which
// breaks every job on that Prometheus rather than only this one.
func validateStaticTargets(me *monv1.MonitoringTargetMetricsEndpoint, fp *field.Path) []Finding {
	base := fp.Child("metricsEndpoint", "staticConfig")
	var findings []Finding
	for i, entry := range me.StaticConfig {
		for j, target := range entry.Targets {
			path := base.Index(i).Child("targets").Index(j)
			switch {
			case strings.TrimSpace(target) == "":
				findings = append(findings, Finding{
					Slug: slugInvalidStaticTarget,
					Err:  field.Required(path, "must be a host:port address"),
				})
			case strings.Contains(target, "/"):
				findings = append(findings, Finding{
					Slug: slugInvalidStaticTarget,
					Err:  field.Invalid(path, target, "must be a host:port address, without a scheme or a path"),
				})
			}
		}
	}
	return findings
}

// validateMTLSScheme rejects an explicit `scheme: http` on a target that asks
// for managed mTLS, which always scrapes over https. It only applies to raw
// chart input: on a stored object the CRD defaults the scheme to http, so an
// explicit http cannot be told apart from an omitted scheme there.
func validateMTLSScheme(mt *monv1.MonitoringTarget, fp *field.Path, o options) []Finding {
	if !o.rawChartInput || mt.Labels[monv1.EnableMTLSLabel] != "true" || mt.Spec.MetricsEndpoint.Scheme != schemeHTTP {
		return nil
	}
	return []Finding{{
		Slug: slugMTLSSchemeConflict,
		Err: field.Forbidden(fp.Child("metricsEndpoint", "scheme"),
			"may not be http together with the monitoring.gdc.goog/enable-mtls label; managed mTLS always scrapes over https"),
	}}
}
