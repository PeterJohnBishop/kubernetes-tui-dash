package k8client

import "k8s.io/client-go/kubernetes"

type KAdmin struct {
	Clientset *kubernetes.Clientset
}
