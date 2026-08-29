package k8client

import (
	"context"
	"fmt"

	v1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListAllDeployments retrieves all namespaces in the cluster
func (k *KAdmin) ListAllDeployments() (*v1.DeploymentList, error) {
	deployments, err := k.Clientset.AppsV1().Deployments(metav1.NamespaceAll).List(
		context.TODO(),
		metav1.ListOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list deployments: %w", err)
	}
	return deployments, nil
}

// GetDeployment retrieves a specific Deployment by name
func (k *KAdmin) GetDeployment(namespace, name string) (*v1.Deployment, error) {
	deployment, err := k.Clientset.AppsV1().Deployments(namespace).Get(
		context.TODO(),
		name,
		metav1.GetOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get deployment: %w", err)
	}
	return deployment, nil
}
