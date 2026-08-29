// Package tui handles the user interface
package tui

import (
	"fmt"
	"sync"

	tea "charm.land/bubbletea/v2"
	"github.com/peterjohnbishop/kubernetes-tui-dash/k8client"
	appsV1 "k8s.io/api/apps/v1"
	coreV1 "k8s.io/api/core/v1"
	"k8s.io/client-go/kubernetes"
)

type Dashboard struct {
	Admin       *k8client.KAdmin
	choices     []string
	cursor      int
	selected    map[int]struct{}
	Clientset   *kubernetes.Clientset
	Nodes       *coreV1.NodeList
	Namespaces  *coreV1.NamespaceList
	Deployments *appsV1.DeploymentList
	Pods        *coreV1.PodList
	Err         error
	Loaded      bool
}

type clusterDataMsg struct {
	nodes       *coreV1.NodeList
	namespaces  *coreV1.NamespaceList
	deployments *appsV1.DeploymentList
	pods        *coreV1.PodList
	err         error
}

func InitialDashboard(admin *k8client.KAdmin) Dashboard {
	return Dashboard{
		Admin:    admin,
		selected: make(map[int]struct{}),
		Loaded:   false,
	}
}

func (d Dashboard) Init() tea.Cmd {
	return func() tea.Msg {
		var (
			nodes       *coreV1.NodeList
			namespaces  *coreV1.NamespaceList
			deployments *appsV1.DeploymentList
			pods        *coreV1.PodList
			firstErr    error
			mu          sync.Mutex
			wg          sync.WaitGroup
		)

		setErr := func(err error) {
			if err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
			}
		}

		wg.Go(func() {
			var err error
			nodes, err = d.Admin.ListAllNodes()
			setErr(err)
		})
		wg.Go(func() {
			var err error
			namespaces, err = d.Admin.ListAllNamespaces()
			setErr(err)
		})
		wg.Go(func() {
			var err error
			deployments, err = d.Admin.ListAllDeployments()
			setErr(err)
		})
		wg.Go(func() {
			var err error
			pods, err = d.Admin.ListAllPods()
			setErr(err)
		})

		wg.Wait()

		return clusterDataMsg{
			nodes:       nodes,
			namespaces:  namespaces,
			deployments: deployments,
			pods:        pods,
			err:         firstErr,
		}
	}
}

func (d Dashboard) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return d, tea.Quit

		case "up", "k":
			if d.cursor > 0 {
				d.cursor--
			}

		case "down", "j":
			if d.cursor < len(d.choices)-1 {
				d.cursor++
			}

		case "enter", "space":
			if _, ok := d.selected[d.cursor]; ok {
				delete(d.selected, d.cursor)
			} else {
				d.selected[d.cursor] = struct{}{}
			}
		}

	case clusterDataMsg:
		if msg.err != nil {
			d.Err = msg.err
			d.Loaded = false
			return d, nil
		}

		d.Nodes = msg.nodes
		d.Namespaces = msg.namespaces
		d.Deployments = msg.deployments
		d.Pods = msg.pods
		d.Loaded = true
		d.Err = nil
		return d, nil
	}

	return d, nil
}

func (d Dashboard) View() tea.View {
	if d.Err != nil {
		return tea.NewView(fmt.Sprintf("Error loading cluster data: %v\n\nPress q to quit.\n", d.Err))
	}

	if !d.Loaded {
		return tea.NewView("Loading cluster resources...\n\nPress q to quit.\n")
	}

	s := ""
	if d.Nodes != nil {
		for _, n := range d.Nodes.Items {
			s += fmt.Sprintf("[ %s ]\n", n.Name)
		}
	}
	s += "\nPress q to quit.\n"

	return tea.NewView(s)
}
