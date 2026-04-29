package main

import (
	"fmt"
	"os/exec"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
)

func formatSize(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for x := n / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%6.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}

func sizeColor(n int64) string {
	switch {
	case n >= 10<<30:
		return "red"
	case n >= 1<<30:
		return "yellow"
	case n >= 100<<20:
		return "green"
	default:
		return "white"
	}
}

func nodeLabel(n *Node, parentSize int64) string {
	pct := 0.0
	if parentSize > 0 {
		pct = float64(n.Size) / float64(parentSize) * 100
	}
	suffix := ""
	if n.IsDir {
		suffix = "/"
	}
	color := sizeColor(n.Size)
	label := fmt.Sprintf("[%s]%10s[-]  %5.1f%%  %s%s",
		color, formatSize(n.Size), pct, n.Name, suffix)
	if n.Err != nil {
		label += " [red](err)[-]"
	}
	return label
}

func buildTreeNode(n *Node, parentSize int64) *tview.TreeNode {
	tn := tview.NewTreeNode(nodeLabel(n, parentSize)).
		SetReference(n).
		SetSelectable(true)
	// Mark dirs with children as expandable but collapsed by default.
	if n.IsDir && len(n.Children) > 0 {
		tn.SetExpanded(false)
	}
	return tn
}

func addChildren(tn *tview.TreeNode, n *Node) {
	for _, c := range n.Children {
		tn.AddChild(buildTreeNode(c, n.Size))
	}
}

func RunTUI(root *Node) error {
	app := tview.NewApplication()

	rootTN := buildTreeNode(root, root.Size)
	addChildren(rootTN, root)
	rootTN.SetExpanded(true)

	tree := tview.NewTreeView().
		SetRoot(rootTN).
		SetCurrentNode(rootTN).
		SetTopLevel(0)

	tree.SetSelectedFunc(func(tn *tview.TreeNode) {
		n := tn.GetReference().(*Node)
		if !n.IsDir {
			return
		}
		if tn.IsExpanded() {
			tn.Collapse()
			return
		}
		if len(tn.GetChildren()) == 0 && len(n.Children) > 0 {
			addChildren(tn, n)
		}
		tn.Expand()
	})

	pathBar := tview.NewTextView().SetDynamicColors(true)
	updatePath := func(tn *tview.TreeNode) {
		if tn == nil {
			return
		}
		n := tn.GetReference().(*Node)
		errStr := ""
		if n.Err != nil {
			errStr = fmt.Sprintf("  [red]%s[-]", n.Err)
		}
		pathBar.SetText(fmt.Sprintf("[yellow]%s[-]%s", n.Path, errStr))
	}
	updatePath(rootTN)
	tree.SetChangedFunc(updatePath)

	help := tview.NewTextView().
		SetDynamicColors(true).
		SetText("[yellow]↑↓[-] navigate  [yellow]enter[-] expand/collapse  " +
			"[yellow]r[-] reveal in Finder  [yellow]o[-] open  [yellow]q[-] quit")

	flex := tview.NewFlex().SetDirection(tview.FlexRow).
		AddItem(pathBar, 1, 0, false).
		AddItem(tree, 0, 1, true).
		AddItem(help, 1, 0, false)

	app.SetInputCapture(func(ev *tcell.EventKey) *tcell.EventKey {
		switch ev.Rune() {
		case 'q':
			app.Stop()
			return nil
		case 'r':
			if cur := tree.GetCurrentNode(); cur != nil {
				n := cur.GetReference().(*Node)
				_ = exec.Command("open", "-R", n.Path).Start()
			}
			return nil
		case 'o':
			if cur := tree.GetCurrentNode(); cur != nil {
				n := cur.GetReference().(*Node)
				_ = exec.Command("open", n.Path).Start()
			}
			return nil
		}
		return ev
	})

	return app.SetRoot(flex, true).EnableMouse(true).Run()
}
