package main

import (
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/peterjohnbishop/kubernetes-tui-dash/k8client"
	"github.com/peterjohnbishop/kubernetes-tui-dash/tui"
)

func main() {
	admin, err := k8client.NewKAdmin("")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Initialization error: %v\n", err)
		os.Exit(1)
	}

	// Pass the non-nil admin pointer to your Dashboard constructor
	p := tea.NewProgram(tui.InitialDashboard(admin))
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "TUI error: %v\n", err)
		os.Exit(1)
	}
}
