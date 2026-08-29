package k8client

import (
	"context"
	"fmt"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/kubernetes"
)

// ListAllNamespaces retrieves all namespaces in the cluster
func (k KAdmin) ListAllNamespaces(clientset *kubernetes.Clientset) (*v1.NamespaceList, error) {
	namespaces, err := clientset.CoreV1().Namespaces().List(
		context.TODO(),
		metav1.ListOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list namespaces: %w", err)
	}
	return namespaces, nil
}

// GetNamespace retrieves a specific Namespace by name
func (k KAdmin) GetNamespace(clientset *kubernetes.Clientset, name string) (*v1.Namespace, error) {
	namespace, err := clientset.CoreV1().Namespaces().Get(
		context.TODO(),
		name,
		metav1.GetOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get namespace: %w", err)
	}
	return namespace, nil
}
