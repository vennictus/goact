//go:build js && wasm

package main

import (
	"fmt"
	"sort"
	"strings"
	"syscall/js"
	"time"

	"github.com/yourname/goact/goact"
)

func (a *App) renderApp() goact.VNode {
	todos := stateTodos(a.State)
	tab := stateString(a.State, "tab", "playground")
	theme := stateString(a.State, "theme", "dark")
	counter := stateInt(a.State, "counter", 0)
	stopwatch := stateInt(a.State, "stopwatchMS", 0)
	running := stateBool(a.State, "stopwatchRunning", false)

	var content goact.VNode
	switch tab {
	case "visualizer":
		content = a.renderVisualizer(todos)
	case "benchmark":
		content = a.renderBenchmark()
	default:
		content = a.renderPlayground(todos)
	}

	sidebar := goact.H("aside", goact.Props{"className": "side-rail"},
		goact.H("h2", goact.Props{"className": "rail-title"}, goact.T("State Widgets")),
		goact.H("div", goact.Props{"className": "rail-card"},
			goact.H("p", goact.Props{"className": "rail-label"}, goact.T("Counter")),
			goact.H("p", goact.Props{"className": "rail-value"}, goact.T(itoa(counter))),
			goact.H("div", goact.Props{"className": "counter-actions"},
				goact.H("button", goact.Props{
					"type":      "button",
					"className": "counter-btn minus",
					"onClick": func(js.Value) {
						a.changeCounter(-1)
					},
				}, goact.T("-1")),
				goact.H("button", goact.Props{
					"type":      "button",
					"className": "counter-btn plus",
					"onClick": func(js.Value) {
						a.changeCounter(1)
					},
				}, goact.T("+1")),
			),
		),
		goact.H("div", goact.Props{"className": "rail-card"},
			goact.H("p", goact.Props{"className": "rail-label"}, goact.T("Stopwatch")),
			goact.H("p", goact.Props{"className": "rail-value mono"}, goact.T(formatStopwatch(stopwatch))),
			goact.H("div", goact.Props{"className": "stopwatch-actions"},
				goact.H("button", goact.Props{
					"type":      "button",
					"className": "control-btn",
					"onClick": func(js.Value) {
						a.toggleStopwatch()
					},
				}, goact.T(map[bool]string{true: "Stop", false: "Start"}[running])),
				goact.H("button", goact.Props{
					"type":      "button",
					"className": "control-btn",
					"onClick": func(js.Value) {
						a.resetStopwatch()
					},
				}, goact.T("Reset")),
			),
		),
	)

	workspace := goact.H("div", goact.Props{"className": "workspace"},
		sidebar,
		goact.H("main", goact.Props{"className": "main-panel"}, content),
	)

	metrics := goact.GetRenderMetrics()
	tree := strings.Join(vnodeTreeLines(content, 0, 4), "\n")

	return goact.H("div", goact.Props{
		"className": "app-root theme-" + theme,
	},
		goact.H("header", goact.Props{"className": "topbar"},
			goact.H("div", goact.Props{"className": "brand"}, goact.T("goact engine")),
			goact.H("nav", goact.Props{"className": "tabs"},
				goact.H("button", goact.Props{
					"type":      "button",
					"className": tabClass(tab == "playground"),
					"onClick": func(js.Value) {
						a.setTab("playground")
					},
				}, goact.T("Playground")),
				goact.H("button", goact.Props{
					"type":      "button",
					"className": tabClass(tab == "visualizer"),
					"onClick": func(js.Value) {
						a.setTab("visualizer")
					},
				}, goact.T("Visualizer")),
				goact.H("button", goact.Props{
					"type":      "button",
					"className": tabClass(tab == "benchmark"),
					"onClick": func(js.Value) {
						a.setTab("benchmark")
					},
				}, goact.T("Benchmark")),
			),
			goact.H("button", goact.Props{
				"type":      "button",
				"className": "theme-switch",
				"onClick": func(js.Value) {
					a.toggleTheme()
				},
			}, goact.T(map[string]string{"dark": "Light", "light": "Dark"}[theme]+" theme")),
		),
		workspace,
		goact.H("aside", goact.Props{"className": "devtools"},
			goact.H("p", goact.Props{"className": "devtools-title"}, goact.T("goact devtools")),
			goact.H("p", goact.Props{"className": "devtools-line"}, goact.T("createDOM: "+itoa(metrics.CreateDOM))),
			goact.H("p", goact.Props{"className": "devtools-line"}, goact.T("patched (reused): "+itoa(metrics.Patched))),
			goact.H("pre", goact.Props{"className": "devtools-tree"}, goact.T(tree)),
		),
	)
}

func (a *App) renderPlayground(todos []Todo) goact.VNode {
	input := stateString(a.State, "input", "")
	filter := stateString(a.State, "filter", "all")
	flashID := stateInt(a.State, "flashID", 0)
	editingID := stateInt(a.State, "editingID", 0)
	editDraft := stateString(a.State, "editDraft", "")
	deleting := stateDeleting(a.State)

	visible := make([]Todo, 0, len(todos))
	activeCount := 0
	doneCount := 0
	for _, todo := range todos {
		if todo.Done {
			doneCount++
		} else {
			activeCount++
		}
		switch filter {
		case "active":
			if !todo.Done {
				visible = append(visible, todo)
			}
		case "done":
			if todo.Done {
				visible = append(visible, todo)
			}
		default:
			visible = append(visible, todo)
		}
	}

	rows := make([]goact.VNode, 0, len(visible))
	for _, todo := range visible {
		id := todo.ID
		rows = append(rows, goact.FC(TodoRow, goact.Props{
			"key":       id,
			"todo":      todo,
			"flashing":  flashID == id,
			"deleting":  deleting[id],
			"editing":   editingID == id,
			"editDraft": editDraft,
			"onToggle": func(js.Value) {
				a.toggleTodo(id)
			},
			"onDelete": func(js.Value) {
				a.deleteTodo(id)
			},
			"onStartEdit": func(js.Value) {
				a.startEdit(id, todo.Text)
			},
			"onDraftInput": func(event js.Value) {
				a.setEditDraft(event.Get("target").Get("value").String())
			},
			"onDraftKey": func(event js.Value) {
				if event.Get("key").String() == "Enter" {
					a.saveEdit(id)
				}
			},
			"onSaveEdit": func(js.Value) {
				a.saveEdit(id)
			},
			"onCancelEdit": func(js.Value) {
				a.cancelEdit()
			},
			"onDragStart": func(js.Value) {
				a.startDrag(id)
			},
			"onDragOver": func(event js.Value) {
				event.Call("preventDefault")
			},
			"onDrop": func(event js.Value) {
				event.Call("preventDefault")
				a.dropOn(id)
			},
		}))
	}
	if len(rows) == 0 {
		rows = append(rows, goact.H("li", goact.Props{
			"key":       "empty-row",
			"className": "empty-row",
		}, goact.T("No todos in this filter.")))
	}

	return goact.H("section", goact.Props{"className": "card"},
		goact.H("header", goact.Props{"className": "card-head"},
			goact.H("h1", goact.Props{"className": "title"}, goact.T("Todo playground")),
			goact.H("span", goact.Props{"className": "pill"}, goact.T(itoa(len(todos))+" nodes")),
		),
		goact.H("p", goact.Props{"className": "subtitle"}, goact.T("Drag rows to reorder. Open devtools panel to verify createDOM is not called for moved keyed items.")),
		goact.H("section", goact.Props{"className": "compose"},
			goact.H("input", goact.Props{
				"id":          "todo-input",
				"className":   "todo-input",
				"value":       input,
				"placeholder": "Add a todo and press Enter",
				"onInput": func(event js.Value) {
					a.setInput(event.Get("target").Get("value").String())
				},
				"onKeydown": func(event js.Value) {
					if event.Get("key").String() == "Enter" {
						a.addTodo()
					}
				},
			}),
			goact.H("button", goact.Props{
				"type":      "button",
				"className": "add-btn",
				"onClick": func(js.Value) {
					a.addTodo()
				},
			}, goact.T("Add")),
		),
		goact.H("section", goact.Props{"className": "toolbar"},
			goact.H("div", goact.Props{"className": "filters"},
				goact.FC(FilterButton, goact.Props{
					"label":  "All",
					"active": filter == "all",
					"onClick": func(js.Value) {
						a.setFilter("all")
					},
				}),
				goact.FC(FilterButton, goact.Props{
					"label":  "Active",
					"active": filter == "active",
					"onClick": func(js.Value) {
						a.setFilter("active")
					},
				}),
				goact.FC(FilterButton, goact.Props{
					"label":  "Done",
					"active": filter == "done",
					"onClick": func(js.Value) {
						a.setFilter("done")
					},
				}),
			),
			goact.H("button", goact.Props{
				"type":      "button",
				"className": "clear-btn",
				"onClick": func(js.Value) {
					a.clearDone()
				},
			}, goact.T("Clear completed")),
		),
		goact.H("ul", goact.Props{"className": "todo-list"}, rows...),
		goact.H("footer", goact.Props{"className": "meta"},
			goact.H("span", nil, goact.T("active "+itoa(activeCount))),
			goact.H("span", nil, goact.T("done "+itoa(doneCount))),
			goact.H("span", nil, goact.T("total "+itoa(len(todos)))),
		),
	)
}

func (a *App) renderVisualizer(todos []Todo) goact.VNode {
	markdown := stateString(a.State, "markdown", "")
	sortBy := stateString(a.State, "sortBy", "created")
	sortAsc := stateBool(a.State, "sortAsc", false)
	stopwatchMS := stateInt(a.State, "stopwatchMS", 0)
	running := stateBool(a.State, "stopwatchRunning", false)

	sorted := sortedTodos(todos, sortBy, sortAsc)
	mdNodes := renderMarkdown(markdown)

	rows := make([]goact.VNode, 0, len(sorted))
	for _, todo := range sorted {
		status := "active"
		if todo.Done {
			status = "done"
		}
		rows = append(rows, goact.H("tr", goact.Props{"key": todo.ID},
			goact.H("td", nil, goact.T(todo.Text)),
			goact.H("td", nil, goact.T(status)),
			goact.H("td", nil, goact.T(time.UnixMilli(todo.CreatedAt).Format("15:04:05"))),
		))
	}

	return goact.H("section", goact.Props{"className": "visual-stack"},
		goact.H("div", goact.Props{"className": "split-grid"},
			goact.H("section", goact.Props{"className": "card"},
				goact.H("h2", goact.Props{"className": "subhead"}, goact.T("Stopwatch component")),
				goact.H("p", goact.Props{"className": "mono timer-face"}, goact.T(formatStopwatch(stopwatchMS))),
				goact.H("p", goact.Props{"className": "subtitle"}, goact.T("Interval is started in DidMount and cleared in WillUnmount.")),
				goact.H("div", goact.Props{"className": "stopwatch-actions"},
					goact.H("button", goact.Props{
						"type":      "button",
						"className": "control-btn",
						"onClick": func(js.Value) {
							a.toggleStopwatch()
						},
					}, goact.T(map[bool]string{true: "Stop", false: "Start"}[running])),
					goact.H("button", goact.Props{
						"type":      "button",
						"className": "control-btn",
						"onClick": func(js.Value) {
							a.resetStopwatch()
						},
					}, goact.T("Reset")),
				),
			),
			goact.H("section", goact.Props{"className": "card markdown-pane"},
				goact.H("h2", goact.Props{"className": "subhead"}, goact.T("Markdown previewer")),
				goact.H("div", goact.Props{"className": "md-grid"},
					goact.H("textarea", goact.Props{
						"className": "md-input",
						"value":     markdown,
						"onInput": func(event js.Value) {
							a.setMarkdown(event.Get("target").Get("value").String())
						},
					}),
					goact.H("div", goact.Props{"className": "md-preview"}, mdNodes...),
				),
			),
		),
		goact.H("section", goact.Props{"className": "card"},
			goact.H("h2", goact.Props{"className": "subhead"}, goact.T("Sortable todo table")),
			goact.H("table", goact.Props{"className": "todo-table"},
				goact.H("thead", nil,
					goact.H("tr", nil,
						goact.H("th", nil, goact.H("button", goact.Props{
							"type":      "button",
							"className": "th-btn",
							"onClick": func(js.Value) {
								a.setSort("name")
							},
						}, goact.T(sortLabel("Name", sortBy, "name", sortAsc)))),
						goact.H("th", nil, goact.H("button", goact.Props{
							"type":      "button",
							"className": "th-btn",
							"onClick": func(js.Value) {
								a.setSort("status")
							},
						}, goact.T(sortLabel("Status", sortBy, "status", sortAsc)))),
						goact.H("th", nil, goact.H("button", goact.Props{
							"type":      "button",
							"className": "th-btn",
							"onClick": func(js.Value) {
								a.setSort("created")
							},
						}, goact.T(sortLabel("Created", sortBy, "created", sortAsc)))),
					),
				),
				goact.H("tbody", nil, rows...),
			),
		),
	)
}

func (a *App) renderBenchmark() goact.VNode {
	items := stateInts(a.State, "benchmark")
	lastMS := stateFloat64(a.State, "benchmarkMS", 0)

	nodes := make([]goact.VNode, 0, len(items))
	for i, item := range items {
		className := "bench-item"
		if i < 8 {
			className += " hot"
		}
		nodes = append(nodes, goact.H("li", goact.Props{
			"key":       item,
			"className": className,
		}, goact.T("node "+itoa(item))))
	}

	return goact.H("section", goact.Props{"className": "card"},
		goact.H("header", goact.Props{"className": "card-head"},
			goact.H("h2", goact.Props{"className": "subhead"}, goact.T("Benchmark / 1000 keyed nodes")),
			goact.H("button", goact.Props{
				"type":      "button",
				"className": "control-btn",
				"onClick": func(js.Value) {
					a.runBenchmarkShuffle()
				},
			}, goact.T("Shuffle")),
		),
		goact.H("p", goact.Props{"className": "subtitle"}, goact.T("Last patch duration: "+fmt.Sprintf("%.3fms", lastMS))),
		goact.H("ul", goact.Props{"className": "bench-list"}, nodes...),
	)
}

func TodoRow(props goact.Props) goact.VNode {
	todo, _ := props["todo"].(Todo)
	flashing, _ := props["flashing"].(bool)
	deleting, _ := props["deleting"].(bool)
	editing, _ := props["editing"].(bool)
	editDraft, _ := props["editDraft"].(string)

	onToggle, _ := props["onToggle"].(func(js.Value))
	onDelete, _ := props["onDelete"].(func(js.Value))
	onStartEdit, _ := props["onStartEdit"].(func(js.Value))
	onDraftInput, _ := props["onDraftInput"].(func(js.Value))
	onDraftKey, _ := props["onDraftKey"].(func(js.Value))
	onSaveEdit, _ := props["onSaveEdit"].(func(js.Value))
	onCancelEdit, _ := props["onCancelEdit"].(func(js.Value))
	onDragStart, _ := props["onDragStart"].(func(js.Value))
	onDragOver, _ := props["onDragOver"].(func(js.Value))
	onDrop, _ := props["onDrop"].(func(js.Value))

	className := "todo-item"
	if todo.Done {
		className += " is-done"
	}
	if flashing {
		className += " is-entering"
	}
	if deleting {
		className += " is-leaving"
	}

	actions := []goact.VNode{
		goact.H("button", goact.Props{
			"type":      "button",
			"className": "toggle-btn",
			"onClick":   onToggle,
		}, goact.T(map[bool]string{true: "Undo", false: "Done"}[todo.Done])),
		goact.H("button", goact.Props{
			"type":      "button",
			"className": "edit-btn",
			"onClick":   onStartEdit,
		}, goact.T("Edit")),
		goact.H("button", goact.Props{
			"type":      "button",
			"className": "delete-btn",
			"onClick":   onDelete,
		}, goact.T("Delete")),
	}

	body := goact.H("div", goact.Props{"className": "todo-main"},
		goact.H("span", goact.Props{"className": "drag-handle"}, goact.T("::")),
		goact.H("span", goact.Props{"className": "todo-text"}, goact.T(todo.Text)),
		goact.H("div", goact.Props{"className": "todo-actions"}, actions...),
	)

	editForm := goact.H("div", goact.Props{"className": "edit-wrap"},
		goact.H("input", goact.Props{
			"className": "edit-input",
			"value":     editDraft,
			"onInput":   onDraftInput,
			"onKeydown": onDraftKey,
		}),
		goact.H("button", goact.Props{
			"type":      "button",
			"className": "save-btn",
			"onClick":   onSaveEdit,
		}, goact.T("Save")),
		goact.H("button", goact.Props{
			"type":      "button",
			"className": "cancel-btn",
			"onClick":   onCancelEdit,
		}, goact.T("Cancel")),
	)

	children := []goact.VNode{body}
	if editing {
		children = append(children, editForm)
	}

	return goact.H("li", goact.Props{
		"className":   className,
		"draggable":   "true",
		"onDragstart": onDragStart,
		"onDragover":  onDragOver,
		"onDrop":      onDrop,
	}, children...)
}

func sortLabel(label string, current string, mine string, asc bool) string {
	if current != mine {
		return label
	}
	arrow := "↑"
	if !asc {
		arrow = "↓"
	}
	return label + " " + arrow
}

func sortedTodos(todos []Todo, sortBy string, sortAsc bool) []Todo {
	out := make([]Todo, len(todos))
	copy(out, todos)
	sort.Slice(out, func(i, j int) bool {
		left := out[i]
		right := out[j]
		var less bool
		switch sortBy {
		case "name":
			less = strings.ToLower(left.Text) < strings.ToLower(right.Text)
		case "status":
			if left.Done == right.Done {
				less = left.CreatedAt < right.CreatedAt
			} else {
				less = !left.Done && right.Done
			}
		default:
			less = left.CreatedAt < right.CreatedAt
		}
		if sortAsc {
			return less
		}
		return !less
	})
	return out
}

func renderMarkdown(value string) []goact.VNode {
	lines := strings.Split(value, "\n")
	out := make([]goact.VNode, 0, len(lines))
	listItems := make([]goact.VNode, 0)
	flushList := func() {
		if len(listItems) == 0 {
			return
		}
		out = append(out, goact.H("ul", goact.Props{
			"key":       "md-list-" + itoa(len(out)),
			"className": "md-list",
		}, listItems...))
		listItems = listItems[:0]
	}

	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			flushList()
			continue
		}
		if strings.HasPrefix(line, "# ") {
			flushList()
			out = append(out, goact.H("h3", goact.Props{
				"key":       "md-h-" + itoa(i),
				"className": "md-h",
			}, goact.T(strings.TrimPrefix(line, "# "))))
			continue
		}
		if strings.HasPrefix(line, "- ") {
			listItems = append(listItems, goact.H("li", goact.Props{
				"key": "md-li-" + itoa(i),
			}, goact.T(strings.TrimPrefix(line, "- "))))
			continue
		}
		flushList()
		out = append(out, goact.H("p", goact.Props{
			"key":       "md-p-" + itoa(i),
			"className": "md-p",
		}, goact.T(line)))
	}
	flushList()
	if len(out) == 0 {
		return []goact.VNode{goact.H("p", goact.Props{"className": "md-p"}, goact.T("Nothing to preview."))}
	}
	return out
}

func vnodeTreeLines(vnode goact.VNode, depth int, maxDepth int) []string {
	if depth > maxDepth {
		return nil
	}

	prefix := strings.Repeat("  ", depth)
	line := prefix
	switch vnode.Type {
	case goact.TextNode:
		line += "text"
	case goact.ComponentNode:
		line += "component"
	default:
		line += "<" + vnode.Tag + ">"
	}
	lines := []string{line}

	for _, child := range vnode.Children {
		lines = append(lines, vnodeTreeLines(child, depth+1, maxDepth)...)
	}
	if vnode.Type == goact.ComponentNode && vnode.Component != nil {
		lines = append(lines, prefix+"  -> component output")
		rendered := vnode.Component(vnode.Props)
		lines = append(lines, vnodeTreeLines(rendered, depth+1, maxDepth)...)
	}
	return lines
}

func tabClass(active bool) string {
	if active {
		return "tab-btn is-active"
	}
	return "tab-btn"
}

func formatStopwatch(ms int) string {
	centis := ms / 10
	minutes := centis / 6000
	seconds := (centis / 100) % 60
	fractions := centis % 100
	return fmt.Sprintf("%02d:%02d:%02d", minutes, seconds, fractions)
}
