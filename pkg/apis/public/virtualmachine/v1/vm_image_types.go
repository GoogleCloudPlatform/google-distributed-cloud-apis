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
	corev1alpha1 "github.com/googlecloudplatform/google-distributed-cloud-apis/pkg/apis/core/v1alpha1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// The list of valid OSes for use.
type OSName string

// These are valid OS names for VM images in GDC. This is a similar concept with
// the OS name in GCE https://cloud.google.com/compute/docs/images/os-details.
// Refer the naming in GCE in
// https://cloud.google.com/sdk/gcloud/reference/compute/images/import#--os

const (
	Ubuntu2004         OSName = "ubuntu-2004"
	Ubuntu2204         OSName = "ubuntu-2204"
	Ubuntu2404         OSName = "ubuntu-2404"
	Windows2019        OSName = "windows-2019"
	Windows2022        OSName = "windows-2022"
	Windows2025        OSName = "windows-2025"
	Windows10          OSName = "windows-10"
	Windows11          OSName = "windows-11"
	RHEL8              OSName = "rhel-8"
	RHEL9              OSName = "rhel-9"
	RockyLinux8        OSName = "rocky-linux-8"
	RockyLinux9        OSName = "rocky-linux-9"
	GDCNodeRockyLinux8 OSName = "gdc-node-rocky-linux-8"
	GDCNodeRockyLinux9 OSName = "gdc-node-rocky-linux-9"
	GardenLinux        OSName = "garden-linux"
	SUSECHost15        OSName = "suse-chost-15"
	ContainerOS        OSName = "container-os"
	Unknown            OSName = "unknown"
)

// OS classification sets (SupportedOSNames, ImportableOSNames, ...) are
// derived from the OS catalog in os_catalog.go.

const (
	// ConditionTypeImageCacheReady indicates whether the image has been cached.
	ConditionTypeImageCacheReady = "ImageCacheReady"
)

// Represents the disk image that can be used on virtual machine.
// +genclient
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName={vmimage, vmimages}
// +gdcloud:manifest:relevant=true,oc=vmm,component=compute,entities="images"
// +gdcloud:manifest:verbs=describe;describe-from-family;list
// +gdcloud:manifest:rbac="describe,describe-from-family,list:project-vm-image-admin;project-vm-admin"
// +gdcloud:manifest:rbac="describe,describe-from-family,list:project-vm-image-viewer;project-vm-viewer"
// +gdcloud:manifest:skipcodegen=true
type VirtualMachineImage struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`
	Spec              VirtualMachineImageSpec   `json:"spec,omitempty"`
	Status            VirtualMachineImageStatus `json:"status,omitempty"`
}

// Defines the specification of the virtual machine image.
type VirtualMachineImageSpec struct {
	// The details of the OS.
	// +kubebuilder:validation:Required.
	OperatingSystem OperatingSystemSpec `json:"operatingSystem"`

	// The minimum size of the disk the image can be applied to.
	// This specifies only the recommended size for the future disks that are
	// created from this image. It does not represent the size of the Image itself.
	// +kubebuilder:validation:Optional.
	MinimumDiskSize *resource.Quantity `json:"minimumDiskSize,omitempty"`

	// Refers to the GCS resource from which image are stored.
	// +kubebuilder:validation:Optional.
	GCS GCSReference `json:"gcs,omitempty"`

	// Refers to the specific family that a particular image belongs to.
	// +kubebuilder:validation:Optional.
	// +kubebuilder:validation:Pattern="^[a-z](?:[-a-z0-9]{0,61}[a-z0-9])?$"
	Family string `json:"family,omitempty"`

	// The timestamp when the virtual machine image build process was initiated.
	BuildTime *metav1.Time `json:"buildTime,omitempty"`
}

// Contains the observed state of the `VirtualMachineImage` object.
type VirtualMachineImageStatus struct {
	// The conditions of the virtual machine image.
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`

	// A list of any errors that occurred during the reconciliation of this resource.
	// +optional
	// Deprecated: Errors is deprecated. Please use ErrorStatus instead.
	Errors []VMMError `json:"errors,omitempty"`
	// ErrorStatus contains any errors that occurred during the reconciliation of this resource.
	// +optional
	ErrorStatus *corev1alpha1.ErrorStatus `json:"errorStatus,omitempty"`

	// The zone where this virtual machine image is stored.
	// +optional
	StorageLocation string `json:"storageLocation,omitempty"`
}

// Contains the operating system information of an image.
type OperatingSystemSpec struct {
	// The name of the OS to which this image belongs, e.g. "windows-2016".
	Name OSName `json:"name"`
}

// Represents the GCS source from which to store the image.
type GCSReference struct {
	// The URL of the GCS object.
	URL string `json:"url"`
}

// Contains a list of `VirtualMachineImage` objects.
// +kubebuilder:object:root=true
type VirtualMachineImageList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`

	Items []VirtualMachineImage `json:"items"`
}

func init() {
	SchemeBuilder.Register(
		&VirtualMachineImage{},
		&VirtualMachineImageList{},
	)
}
