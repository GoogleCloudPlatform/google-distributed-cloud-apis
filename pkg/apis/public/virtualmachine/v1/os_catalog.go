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

import "k8s.io/apimachinery/pkg/util/sets"

// OSFamily is the broad kernel family of an OS.
type OSFamily string

// OSDistro is the distribution within a family.
type OSDistro string

const (
	OSFamilyLinux   OSFamily = "linux"
	OSFamilyWindows OSFamily = "windows"
	OSFamilyUnknown OSFamily = "unknown"
)

const (
	OSDistroUbuntu        OSDistro = "ubuntu"
	OSDistroRocky         OSDistro = "rocky"
	OSDistroRHEL          OSDistro = "rhel"
	OSDistroSUSE          OSDistro = "suse"
	OSDistroGardenLinux   OSDistro = "garden-linux"
	OSDistroContainerOS   OSDistro = "container-os"
	OSDistroWindowsServer OSDistro = "windows-server"
	OSDistroWindowsClient OSDistro = "windows-client"
	OSDistroUnknown       OSDistro = "unknown"
)

// OSDescriptor is the single source of truth for what an OSName is, where it
// may be used, and which rollout gate (if any) governs it. Every
// OS-classification set exported by this package, and the gate registry in
// oc/vmm/pkg/osfeature, is derived from the osCatalog table below; onboarding
// a new OS means adding one row here instead of editing scattered lists.
//
// +kubebuilder:object:generate=false
type OSDescriptor struct {
	Name   OSName
	Family OSFamily
	Distro OSDistro

	// CustomerFacing: accepted on VirtualMachineImage.spec.os (SupportedOSNames).
	CustomerFacing bool
	// NodeVM: internal GDC cluster node image, never customer-selectable.
	NodeVM bool
	// ImportableBYO: accepted by VirtualMachineImageImport (ImportableOSNames).
	ImportableBYO bool
	// PackagableVM: accepted by `gdcloud artifacts vm-images package --os`
	// (virtualmachineview/v1alpha1.SupportedOSNames).
	PackagableVM bool

	// Rollout gate (optional). FeatureGate names the VMM FeatureGate feature
	// that governs this OS; empty means the OS is not gated. The remaining
	// fields say where the gate applies. Plain data only: the binding to the
	// runtime featuregate library lives in oc/vmm/pkg/osfeature, which derives
	// its registry from this table.
	FeatureGate string
	// GateGoldenDistro: golden images are distributed to an org only when the
	// gate is enabled (oc/vmm/pkg/org).
	GateGoldenDistro bool
	// GateBootAndImport: booting a VM from, or importing a BYO image of, this
	// OS is allowed only when the gate is enabled (oc/vmm/internal/validation).
	GateBootAndImport bool
	// PkgRepoParam, when non-empty, is the package-repos Helm runtime
	// parameter that mirrors the gate's enablement.
	PkgRepoParam string

	// BYO image import behaviour (only meaningful when ImportableBYO).
	// BYOSkipTranslation: the image is immutable and ships every required
	// package, so image-controller never runs in-cluster guest translation
	// and prepareImage must stay false (e.g., Garden Linux).
	BYOSkipTranslation bool
	// BYOWorkerOS: the golden OS that boots the translation worker VM for
	// this guest OS. It must be an Ubuntu OS without a feature gate. Empty
	// selects DefaultBYOTranslationWorkerOS.
	BYOWorkerOS OSName
}

// Every row lists every attribute explicitly (including false / "") so the
// whole picture for an OS is visible in one place.
var osCatalog = []OSDescriptor{
	{
		Name: Ubuntu2004, Family: OSFamilyLinux, Distro: OSDistroUbuntu,
		CustomerFacing: true, NodeVM: false, ImportableBYO: true, PackagableVM: true,
		FeatureGate: "", GateGoldenDistro: false, GateBootAndImport: false, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		// Translating an Ubuntu 22.04 BYO image on an Ubuntu 22.04 worker
		// confuses the translation script about which disk is the guest
		Name: Ubuntu2204, Family: OSFamilyLinux, Distro: OSDistroUbuntu,
		CustomerFacing: true, NodeVM: false, ImportableBYO: true, PackagableVM: true,
		FeatureGate: "", GateGoldenDistro: false, GateBootAndImport: false, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: Ubuntu2004,
	},
	{
		Name: Ubuntu2404, Family: OSFamilyLinux, Distro: OSDistroUbuntu,
		CustomerFacing: true, NodeVM: false, ImportableBYO: true, PackagableVM: true,
		FeatureGate: "", GateGoldenDistro: false, GateBootAndImport: false, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		Name: Windows2019, Family: OSFamilyWindows, Distro: OSDistroWindowsServer,
		CustomerFacing: true, NodeVM: false, ImportableBYO: true, PackagableVM: true,
		FeatureGate: "", GateGoldenDistro: false, GateBootAndImport: false, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		Name: Windows2022, Family: OSFamilyWindows, Distro: OSDistroWindowsServer,
		CustomerFacing: true, NodeVM: false, ImportableBYO: true, PackagableVM: true,
		FeatureGate: "VMMWindows2022", GateGoldenDistro: false, GateBootAndImport: true, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		Name: Windows2025, Family: OSFamilyWindows, Distro: OSDistroWindowsServer,
		CustomerFacing: true, NodeVM: false, ImportableBYO: true, PackagableVM: true,
		FeatureGate: "VMMWindows2025", GateGoldenDistro: false, GateBootAndImport: true, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		Name: Windows10, Family: OSFamilyWindows, Distro: OSDistroWindowsClient,
		CustomerFacing: true, NodeVM: false, ImportableBYO: true, PackagableVM: true,
		FeatureGate: "", GateGoldenDistro: false, GateBootAndImport: false, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		Name: Windows11, Family: OSFamilyWindows, Distro: OSDistroWindowsClient,
		CustomerFacing: true, NodeVM: false, ImportableBYO: true, PackagableVM: true,
		FeatureGate: "VMMWindows11", GateGoldenDistro: false, GateBootAndImport: true, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		Name: RHEL8, Family: OSFamilyLinux, Distro: OSDistroRHEL,
		CustomerFacing: true, NodeVM: false, ImportableBYO: true, PackagableVM: true,
		FeatureGate: "", GateGoldenDistro: false, GateBootAndImport: false, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		// RHEL 9 BYO translation installs packages from the Rocky 9 repos,
		// hence the package-repos parameter.
		Name: RHEL9, Family: OSFamilyLinux, Distro: OSDistroRHEL,
		CustomerFacing: true, NodeVM: false, ImportableBYO: true, PackagableVM: true,
		FeatureGate: "VMMBYORHEL9", GateGoldenDistro: false, GateBootAndImport: true, PkgRepoParam: "vmmBYORHEL9Enabled",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		Name: RockyLinux8, Family: OSFamilyLinux, Distro: OSDistroRocky,
		CustomerFacing: true, NodeVM: false, ImportableBYO: false, PackagableVM: true,
		FeatureGate: "", GateGoldenDistro: false, GateBootAndImport: false, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		Name: RockyLinux9, Family: OSFamilyLinux, Distro: OSDistroRocky,
		CustomerFacing: true, NodeVM: false, ImportableBYO: false, PackagableVM: true,
		FeatureGate: "VMMGoldenRocky9", GateGoldenDistro: true, GateBootAndImport: false, PkgRepoParam: "vmmGoldenRocky9Enabled",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		Name: GDCNodeRockyLinux8, Family: OSFamilyLinux, Distro: OSDistroRocky,
		CustomerFacing: false, NodeVM: true, ImportableBYO: false, PackagableVM: false,
		FeatureGate: "", GateGoldenDistro: false, GateBootAndImport: false, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		Name: GDCNodeRockyLinux9, Family: OSFamilyLinux, Distro: OSDistroRocky,
		CustomerFacing: false, NodeVM: true, ImportableBYO: false, PackagableVM: false,
		FeatureGate: "", GateGoldenDistro: false, GateBootAndImport: false, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		// Garden Linux images are immutable and ship the guest packages, so
		// BYO import never translates them.
		Name: GardenLinux, Family: OSFamilyLinux, Distro: OSDistroGardenLinux,
		CustomerFacing: true, NodeVM: false, ImportableBYO: true, PackagableVM: false,
		FeatureGate: "", GateGoldenDistro: false, GateBootAndImport: false, PkgRepoParam: "",
		BYOSkipTranslation: true, BYOWorkerOS: "",
	},
	{
		Name: SUSECHost15, Family: OSFamilyLinux, Distro: OSDistroSUSE,
		CustomerFacing: true, NodeVM: false, ImportableBYO: true, PackagableVM: false,
		FeatureGate: "", GateGoldenDistro: false, GateBootAndImport: false, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		Name: ContainerOS, Family: OSFamilyLinux, Distro: OSDistroContainerOS,
		CustomerFacing: true, NodeVM: false, ImportableBYO: false, PackagableVM: false,
		FeatureGate: "", GateGoldenDistro: false, GateBootAndImport: false, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
	{
		Name: Unknown, Family: OSFamilyUnknown, Distro: OSDistroUnknown,
		CustomerFacing: true, NodeVM: false, ImportableBYO: false, PackagableVM: false,
		FeatureGate: "", GateGoldenDistro: false, GateBootAndImport: false, PkgRepoParam: "",
		BYOSkipTranslation: false, BYOWorkerOS: "",
	},
}

// filterOSNames returns the names of all catalog rows matching pred.
func filterOSNames(pred func(OSDescriptor) bool) sets.String {
	out := sets.NewString()
	for _, d := range osCatalog {
		if pred(d) {
			out.Insert(string(d.Name))
		}
	}
	return out
}

// The exported sets below keep their historical names and membership; they
// are now derived from osCatalog instead of being maintained by hand.
var (
	// SupportedOSNames are the customer-visible OS names accepted on VM images.
	SupportedOSNames = filterOSNames(func(d OSDescriptor) bool { return d.CustomerFacing })

	// WindowsServerOSNames are the valid OS names for Windows Server images.
	WindowsServerOSNames = filterOSNames(func(d OSDescriptor) bool { return d.Distro == OSDistroWindowsServer })

	// WindowsClientOSNames are the valid OS names for Windows Client images.
	WindowsClientOSNames = filterOSNames(func(d OSDescriptor) bool { return d.Distro == OSDistroWindowsClient })

	// ImportableWindowsOSNames are the valid Windows OS names for BYO image import.
	ImportableWindowsOSNames = filterOSNames(func(d OSDescriptor) bool { return d.Family == OSFamilyWindows && d.ImportableBYO })

	// ImportableOSNames are the valid OS names for BYO image import.
	ImportableOSNames = filterOSNames(func(d OSDescriptor) bool { return d.ImportableBYO })

	// PackagableVMOSNames are the customer OS names accepted by `gdcloud artifacts vm-images package`.
	PackagableVMOSNames = filterOSNames(func(d OSDescriptor) bool { return d.PackagableVM })

	// NodeVMOSNames are the OS names used by GDC cluster node VM images.
	NodeVMOSNames = filterOSNames(func(d OSDescriptor) bool { return d.NodeVM })
)

// IsLinuxOS reports whether name is a Linux-family OS (including internal
// node-VM OSes). Unknown and unregistered names return false.
func IsLinuxOS(name OSName) bool {
	d, ok := LookupOS(name)
	return ok && d.Family == OSFamilyLinux
}

// IsWindowsOS reports whether name is a Windows OS.
func IsWindowsOS(name OSName) bool {
	d, ok := LookupOS(name)
	return ok && d.Family == OSFamilyWindows
}

// IsUbuntuOS reports whether name is an Ubuntu OS.
func IsUbuntuOS(name OSName) bool {
	d, ok := LookupOS(name)
	return ok && d.Distro == OSDistroUbuntu
}

// DefaultBYOTranslationWorkerOS boots the BYO translation worker VM unless the
// guest OS's catalog row names a different BYOWorkerOS.
const DefaultBYOTranslationWorkerOS = Ubuntu2204

// IsUntranslatedBYOOS reports whether BYO images of name are imported as-is,
// without in-cluster guest translation (OSDescriptor.BYOSkipTranslation).
func IsUntranslatedBYOOS(name OSName) bool {
	d, ok := LookupOS(name)
	return ok && d.BYOSkipTranslation
}

// BYOTranslationWorkerOS returns the golden Linux OS that boots the worker VM
// used to translate a BYO image of name.
func BYOTranslationWorkerOS(name OSName) OSName {
	if d, ok := LookupOS(name); ok && d.BYOWorkerOS != "" {
		return d.BYOWorkerOS
	}
	return DefaultBYOTranslationWorkerOS
}

// AllOSDescriptors returns a copy of the catalog.
func AllOSDescriptors() []OSDescriptor {
	out := make([]OSDescriptor, len(osCatalog))
	copy(out, osCatalog)
	return out
}

// osByName indexes osCatalog by Name for O(1) lookups; the slice stays the
// source of truth so iteration order is stable.
var osByName = func() map[OSName]OSDescriptor {
	m := make(map[OSName]OSDescriptor, len(osCatalog))
	for _, d := range osCatalog {
		if _, dup := m[d.Name]; dup {
			panic("duplicate OS catalog entry: " + string(d.Name))
		}
		m[d.Name] = d
	}
	return m
}()

// LookupOS returns the descriptor for name, if registered.
func LookupOS(name OSName) (OSDescriptor, bool) {
	d, ok := osByName[name]
	return d, ok
}
