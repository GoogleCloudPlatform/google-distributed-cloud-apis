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

package common

import (
	"path/filepath"
	"strings"
	"time"

	occoreapi "github.com/googlecloudplatform/google-distributed-cloud-apis/pkg/apis/public/dbs/omnicore/core/v1"
	"golang.org/x/mod/semver"
	corev1 "k8s.io/api/core/v1"
)

const (
	DBEngine           = "postgresql"
	defaultStorageSize = "1Gi"
	DefaultObsDiskSize = "80Gi"
	PostgresPort       = 5432

	// 2345 is the postgres uid/gid
	DefaultUID = int64(2345)
	DefaultGID = int64(2345)

	ObsMount  = "/obs"
	DataMount = "/pgdata"

	L2OperatorTLSVolume              = "l2-operator-tls"
	DBDaemonTLSVolume                = "dbd-tls"
	PostgresOperatorCertResourceName = "l2-operator"
	PostgresOperatorNsName           = "dbs-postgres-system"

	// A database is created by default on each postgresql server
	DefaultDatabase = "postgres"

	HAProbePeriod           = 30 * time.Second
	HAHealthcheckSyncPeriod = 30 * time.Second

	// LogrotateV2StartingVersion is the first control plane agents version
	// where logrotate v2 container arguments (such as db_user) are supported.
	LogrotateV2StartingVersion = "0.17.13"

	// THPStartingVersion is the first dataplane/CPA version where Transparent Huge Pages (THP)
	// kernel tuning is configured on the database StatefulSet init container.
	THPStartingVersion = "0.17.21"
)

var (
	DataDisk = occoreapi.DiskSpec{
		Name: occoreapi.DataDisk,
		Size: defaultStorageSize,
	}

	ObsDisk = occoreapi.DiskSpec{
		Name: occoreapi.ObsDisk,
		Size: DefaultObsDiskSize,
	}

	// DiagnosticDir is the directory holding database diagnostic logs
	DiagnosticDir = filepath.Join(ObsMount, "diagnostic")
	// DiagnosticLogsPattern is the path pattern for database diagnostic logs
	// The database log_filename in dbdaemon should be kept in sync with this value.
	DiagnosticLogsPattern = filepath.Join(DiagnosticDir, "postgresql.log")
	// LogRetention specifies how long the log will be purged, if a
	// log file’s modTime is earlier than LogRetention from now, it will be removed from the disk.
	LogRetention = 24 * time.Hour

	AuditLogsPattern    = []string{filepath.Join(DiagnosticDir, "postgresql.audit")}
	InternalLogsPattern = []string{filepath.Join(DiagnosticDir, "postgresql.internal")}

	LogArchiveDir = filepath.Join(DiagnosticDir, "archive")

	TLSVM = corev1.VolumeMount{
		MountPath: "/tls",
		Name:      "tls",
	}
)

func SupportsLogrotateV2(cpaVersion string) bool {
	return isVersionAtLeast(cpaVersion, LogrotateV2StartingVersion)
}

func SupportsTHP(cpaVersion string) bool {
	return isVersionAtLeast(cpaVersion, THPStartingVersion)
}

func isVersionAtLeast(cpaVersion, startingVersion string) bool {
	if cpaVersion == "" {
		return false
	}

	// For example, remove "-rc109" from "v0.17.13-rc109".
	formattedVersion := toSemVerFormat(cpaVersion)
	preRelease := semver.Prerelease(formattedVersion)
	formattedVersion = strings.TrimSuffix(formattedVersion, preRelease)

	if !semver.IsValid(formattedVersion) ||
		semver.MajorMinor(formattedVersion) == "v0.0" {
		// Invalid semantic cpaVersion or v0.0 is likely a test or dev build.
		return true
	}
	return semver.Compare(formattedVersion, toSemVerFormat(startingVersion)) >= 0
}

func toSemVerFormat(version string) string {
	return "v" + strings.TrimPrefix(version, "v")
}
