/*
Copyright 2025.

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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// EDIT THIS FILE!  THIS IS SCAFFOLDING FOR YOU TO OWN!
// NOTE: json tags are required.  Any new fields you add must have json tags for the fields to be serialized.

// OpenTableCatalogSpec defines the desired state of OpenTableCatalog.
type OpenTableCatalogSpec struct {
	// INSERT ADDITIONAL SPEC FIELDS - desired state of cluster
	// Important: Run "make" to regenerate code after modifying this file

	// Foo is an example field of OpenTableCatalog. Edit opentablecatalog_types.go to remove/update
	Foo string `json:"foo,omitempty"`
}

// OpenTableCatalogStatus defines the observed state of OpenTableCatalog.
type OpenTableCatalogStatus struct {
	// INSERT ADDITIONAL STATUS FIELD - define observed state of cluster
	// Important: Run "make" to regenerate code after modifying this file
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// OpenTableCatalog is the Schema for the opentablecatalogs API.
type OpenTableCatalog struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   OpenTableCatalogSpec   `json:"spec,omitempty"`
	Status OpenTableCatalogStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// OpenTableCatalogList contains a list of OpenTableCatalog.
type OpenTableCatalogList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []OpenTableCatalog `json:"items"`
}

func init() {
	SchemeBuilder.Register(&OpenTableCatalog{}, &OpenTableCatalogList{})
}
