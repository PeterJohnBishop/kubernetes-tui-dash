package main

import (
	"fmt"

	"github.com/peterjohnbishop/kubernetes-tui-dash/k8client"
)

func main() {
	k := &k8client.KAdmin{}

	clientset := k.Connect()

	nodes, err := k.ListAllNodes(clientset)
	if err != nil {
		fmt.Printf("error fetching cluster nodes: %s", err.Error())
	}
	for _, n := range nodes.Items {
		fmt.Printf("Node %s\n", n.Name)
	}
}
