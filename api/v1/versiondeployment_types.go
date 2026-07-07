/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

type ProbeSpec struct {
	Path string `json:"path"`
	Port int32  `json:"port"`
}

type ResourceConfig struct {
	Cpu    string `json:"cpu,omitempty"`
	Memory string `json:"memory,omitempty"`
}

type ResourcesSpec struct {
	Requests ResourceConfig `json:"requests,omitempty"`
	Limits   ResourceConfig `json:"limits,omitempty"`
}

type ComponentSpec struct {
	Name          string        `json:"name"`
	Image         string        `json:"image"`
	Replicas      *int32        `json:"replicas,omitempty"`
	ServerPort    int32         `json:"serverPort,omitempty"`
	Probe         ProbeSpec     `json:"probe,omitempty"`
	Resources     ResourcesSpec `json:"resources,omitempty"`
	ConfigMapData string        `json:"configMapData,omitempty"`
}

// VersionDeploymentSpec defines the desired state of VersionDeployment
type VersionDeploymentSpec struct {
	// Version is the version tag for the deployment, e.g., "feat-20250521"
	Version string `json:"version"`

	// Components
	Components []ComponentSpec `json:"components"`
}

// VersionDeploymentStatus defines the observed state of VersionDeployment.
type VersionDeploymentStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// For Kubernetes API conventions, see:
	// https://github.com/kubernetes/community/blob/master/contributors/devel/sig-architecture/api-conventions.md#typical-status-properties

	// conditions represent the current state of the VersionDeployment resource.
	// Each condition has a unique type and reflects the status of a specific aspect of the resource.
	//
	// Standard condition types include:
	// - "Available": the resource is fully functional
	// - "Progressing": the resource is being created or updated
	// - "Degraded": the resource failed to reach or maintain its desired state
	//
	// The status of each condition is one of True, False, or Unknown.
	// +listType=map
	// +listMapKey=type
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// VersionDeployment is the Schema for the versiondeployments API
type VersionDeployment struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of VersionDeployment
	// +required
	Spec VersionDeploymentSpec `json:"spec"`

	// status defines the observed state of VersionDeployment
	// +optional
	Status VersionDeploymentStatus `json:"status,omitzero"`
}

// +kubebuilder:object:root=true

// VersionDeploymentList contains a list of VersionDeployment
type VersionDeploymentList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []VersionDeployment `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &VersionDeployment{}, &VersionDeploymentList{})
		return nil
	})
}
