package k8client

import (
	"context"
	"fmt"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListAllPods retrieves all pods across all namespaces in the cluster
func (k *KAdmin) ListAllPods() (*v1.PodList, error) {
	pods, err := k.Clientset.CoreV1().Pods(metav1.NamespaceAll).List(
		context.TODO(),
		metav1.ListOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to list pods: %w", err)
	}

	return pods, nil
}

// GetPod retrieves a specific Node by name
func (k KAdmin) GetPod(namespace, name string) (*v1.Pod, error) {
	pod, err := k.Clientset.CoreV1().Pods(namespace).Get(
		context.TODO(),
		name,
		metav1.GetOptions{},
	)
	if err != nil {
		return nil, fmt.Errorf("failed to get pod: %w", err)
	}
	return pod, nil
}
