package k8client

import (
	"context"
	"fmt"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListAllNamespaces retrieves all namespaces in the cluster
func (k *KAdmin) ListAllNamespaces() (*v1.NamespaceList, error) {
	namespaces, err := k.Clientset.CoreV1().Namespaces().List(
		context.TODO(),
		metav1.ListOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list namespaces: %w", err)
	}
	return namespaces, nil
}

// GetNamespace retrieves a specific Namespace by name
func (k *KAdmin) GetNamespace(name string) (*v1.Namespace, error) {
	namespace, err := k.Clientset.CoreV1().Namespaces().Get(
		context.TODO(),
		name,
		metav1.GetOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get namespace: %w", err)
	}
	return namespace, nil
}
