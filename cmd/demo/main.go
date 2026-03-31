//go:build js && wasm

package main

import (
	"math/rand"
	"strconv"
	"strings"
	"syscall/js"
	"time"

	"github.com/yourname/goact/goact"
)

type Todo struct {
	ID        int
	Text      string
	Done      bool
	CreatedAt int64
}

type App struct {
	goact.BaseComponent
	nextID     int
	dragID     int
	intervalID int
	tickFn     js.Func
	tickBound  bool
}

func (a *App) Init(props goact.Props) {
	a.BaseComponent.Init(props)
	now := time.Now().UnixMilli()
	seed := []Todo{
		{ID: 1, Text: "Write Go VDOM primitives", Done: true, CreatedAt: now - 180000},
		{ID: 2, Text: "Fix keyed patching focus behavior", Done: false, CreatedAt: now - 120000},
		{ID: 3, Text: "Ship polished wasm UI", Done: false, CreatedAt: now - 60000},
	}
	a.nextID = 4
	a.State["todos"] = seed
	a.State["input"] = ""
	a.State["filter"] = "all"
	a.State["counter"] = 0
	a.State["theme"] = "dark"
	a.State["tab"] = "playground"
	a.State["markdown"] = "# goact\\n- keyed patching\\n- wasm demo\\n\\nEdit this text."
	a.State["sortBy"] = "created"
	a.State["sortAsc"] = false
	a.State["flashID"] = 0
	a.State["editingID"] = 0
	a.State["editDraft"] = ""
	a.State["deleting"] = map[int]bool{}
	a.State["benchmark"] = initBenchmarkList(1000)
	a.State["benchmarkMS"] = 0.0
	a.State["stopwatchRunning"] = false
	a.State["stopwatchMS"] = 0
}

func (a *App) DidMount() {
	doc := js.Global().Get("document")
	input := doc.Call("getElementById", "todo-input")
	if input.Truthy() {
		input.Call("focus")
	}

	a.tickFn = js.FuncOf(func(this js.Value, args []js.Value) any {
		if !stateBool(a.State, "stopwatchRunning", false) {
			return nil
		}
		a.SetState(func(s goact.State) goact.State {
			s["stopwatchMS"] = stateInt(s, "stopwatchMS", 0) + 10
			return s
		})
		return nil
	})
	a.tickBound = true
	a.intervalID = js.Global().Call("setInterval", a.tickFn, 10).Int()
}

func (a *App) WillUnmount() {
	if a.intervalID != 0 {
		js.Global().Call("clearInterval", a.intervalID)
		a.intervalID = 0
	}
	if a.tickBound {
		a.tickFn.Release()
		a.tickBound = false
	}
}

func (a *App) addTodo() {
	newID := 0
	a.SetState(func(s goact.State) goact.State {
		input := strings.TrimSpace(stateString(s, "input", ""))
		if input == "" {
			return s
		}

		todos := stateTodos(s)
		insertAt := len(todos)
		for i, todo := range todos {
			if todo.Done {
				insertAt = i
				break
			}
		}

		next := Todo{
			ID:        a.nextID,
			Text:      input,
			Done:      false,
			CreatedAt: time.Now().UnixMilli(),
		}
		a.nextID++
		newID = next.ID

		updated := make([]Todo, 0, len(todos)+1)
		updated = append(updated, todos[:insertAt]...)
		updated = append(updated, next)
		updated = append(updated, todos[insertAt:]...)

		s["todos"] = updated
		s["input"] = ""
		s["flashID"] = newID
		return s
	})

	if newID != 0 {
		a.after(260, func() {
			a.SetState(func(s goact.State) goact.State {
				if stateInt(s, "flashID", 0) == newID {
					s["flashID"] = 0
				}
				return s
			})
		})
	}
}

func (a *App) setInput(value string) {
	a.SetState(func(s goact.State) goact.State {
		s["input"] = value
		return s
	})
}

func (a *App) setFilter(filter string) {
	a.SetState(func(s goact.State) goact.State {
		s["filter"] = filter
		return s
	})
}

func (a *App) toggleTodo(id int) {
	a.SetState(func(s goact.State) goact.State {
		todos := stateTodos(s)
		updated := make([]Todo, len(todos))
		copy(updated, todos)
		for i := range updated {
			if updated[i].ID == id {
				updated[i].Done = !updated[i].Done
				break
			}
		}
		s["todos"] = updated
		return s
	})
}

func (a *App) deleteTodo(id int) {
	a.SetState(func(s goact.State) goact.State {
		deleting := stateDeleting(s)
		deleting[id] = true
		s["deleting"] = deleting
		return s
	})

	a.after(220, func() {
		a.SetState(func(s goact.State) goact.State {
			todos := stateTodos(s)
			updated := make([]Todo, 0, len(todos))
			for _, todo := range todos {
				if todo.ID != id {
					updated = append(updated, todo)
				}
			}
			deleting := stateDeleting(s)
			delete(deleting, id)
			s["deleting"] = deleting
			s["todos"] = updated
			if stateInt(s, "editingID", 0) == id {
				s["editingID"] = 0
				s["editDraft"] = ""
			}
			return s
		})
	})
}

func (a *App) clearDone() {
	a.SetState(func(s goact.State) goact.State {
		todos := stateTodos(s)
		updated := make([]Todo, 0, len(todos))
		for _, todo := range todos {
			if !todo.Done {
				updated = append(updated, todo)
			}
		}
		s["todos"] = updated
		return s
	})
}

func (a *App) changeCounter(delta int) {
	a.SetState(func(s goact.State) goact.State {
		s["counter"] = stateInt(s, "counter", 0) + delta
		return s
	})
}

func (a *App) resetCounter() {
	a.SetState(func(s goact.State) goact.State {
		s["counter"] = 0
		return s
	})
}

func (a *App) setTab(tab string) {
	a.SetState(func(s goact.State) goact.State {
		s["tab"] = tab
		return s
	})
}

func (a *App) toggleTheme() {
	a.SetState(func(s goact.State) goact.State {
		if stateString(s, "theme", "dark") == "dark" {
			s["theme"] = "light"
		} else {
			s["theme"] = "dark"
		}
		return s
	})
}

func (a *App) toggleStopwatch() {
	a.SetState(func(s goact.State) goact.State {
		s["stopwatchRunning"] = !stateBool(s, "stopwatchRunning", false)
		return s
	})
}

func (a *App) resetStopwatch() {
	a.SetState(func(s goact.State) goact.State {
		s["stopwatchRunning"] = false
		s["stopwatchMS"] = 0
		return s
	})
}

func (a *App) setMarkdown(value string) {
	a.SetState(func(s goact.State) goact.State {
		s["markdown"] = value
		return s
	})
}

func (a *App) setSort(column string) {
	a.SetState(func(s goact.State) goact.State {
		current := stateString(s, "sortBy", "created")
		asc := stateBool(s, "sortAsc", false)
		if current == column {
			s["sortAsc"] = !asc
		} else {
			s["sortBy"] = column
			s["sortAsc"] = true
		}
		return s
	})
}

func (a *App) runBenchmarkShuffle() {
	start := js.Global().Get("performance").Call("now").Float()
	a.SetState(func(s goact.State) goact.State {
		items := stateInts(s, "benchmark")
		rand.Shuffle(len(items), func(i, j int) {
			items[i], items[j] = items[j], items[i]
		})
		s["benchmark"] = items
		return s
	})
	elapsed := js.Global().Get("performance").Call("now").Float() - start
	a.SetState(func(s goact.State) goact.State {
		s["benchmarkMS"] = elapsed
		return s
	})
}

func (a *App) startEdit(id int, text string) {
	a.SetState(func(s goact.State) goact.State {
		s["editingID"] = id
		s["editDraft"] = text
		return s
	})
}

func (a *App) setEditDraft(value string) {
	a.SetState(func(s goact.State) goact.State {
		s["editDraft"] = value
		return s
	})
}

func (a *App) saveEdit(id int) {
	a.SetState(func(s goact.State) goact.State {
		nextText := strings.TrimSpace(stateString(s, "editDraft", ""))
		if nextText == "" {
			return s
		}
		todos := stateTodos(s)
		updated := make([]Todo, len(todos))
		copy(updated, todos)
		for i := range updated {
			if updated[i].ID == id {
				updated[i].Text = nextText
				break
			}
		}
		s["todos"] = updated
		s["editingID"] = 0
		s["editDraft"] = ""
		return s
	})
}

func (a *App) cancelEdit() {
	a.SetState(func(s goact.State) goact.State {
		s["editingID"] = 0
		s["editDraft"] = ""
		return s
	})
}

func (a *App) startDrag(id int) {
	a.dragID = id
}

func (a *App) dropOn(targetID int) {
	dragID := a.dragID
	if dragID == 0 || dragID == targetID {
		return
	}
	a.dragID = 0
	a.SetState(func(s goact.State) goact.State {
		todos := stateTodos(s)
		from := -1
		to := -1
		for i, todo := range todos {
			if todo.ID == dragID {
				from = i
			}
			if todo.ID == targetID {
				to = i
			}
		}
		if from == -1 || to == -1 || from == to {
			return s
		}

		item := todos[from]
		without := make([]Todo, 0, len(todos)-1)
		without = append(without, todos[:from]...)
		without = append(without, todos[from+1:]...)
		if from < to {
			to--
		}
		reordered := make([]Todo, 0, len(todos))
		reordered = append(reordered, without[:to]...)
		reordered = append(reordered, item)
		reordered = append(reordered, without[to:]...)
		s["todos"] = reordered
		return s
	})
}

func (a *App) after(delayMS int, fn func()) {
	if fn == nil {
		return
	}
	var cb js.Func
	cb = js.FuncOf(func(this js.Value, args []js.Value) any {
		fn()
		cb.Release()
		return nil
	})
	js.Global().Call("setTimeout", cb, delayMS)
}

func (a *App) Render() goact.VNode {
	return a.renderApp()
}

func FilterButton(props goact.Props) goact.VNode {
	label := stateString(props, "label", "")
	active, _ := props["active"].(bool)
	onClick, _ := props["onClick"].(func(js.Value))
	className := "filter-btn"
	if active {
		className += " is-active"
	}
	return goact.H("button", goact.Props{
		"type":      "button",
		"className": className,
		"onClick":   onClick,
	}, goact.T(label))
}

func stateTodos(state map[string]any) []Todo {
	value, ok := state["todos"].([]Todo)
	if !ok || value == nil {
		return nil
	}
	out := make([]Todo, len(value))
	copy(out, value)
	return out
}

func stateString(state map[string]any, key string, fallback string) string {
	value, ok := state[key].(string)
	if !ok {
		return fallback
	}
	return value
}

func stateInt(state map[string]any, key string, fallback int) int {
	value, ok := state[key].(int)
	if !ok {
		return fallback
	}
	return value
}

func stateFloat64(state map[string]any, key string, fallback float64) float64 {
	value, ok := state[key].(float64)
	if !ok {
		return fallback
	}
	return value
}

func stateBool(state map[string]any, key string, fallback bool) bool {
	value, ok := state[key].(bool)
	if !ok {
		return fallback
	}
	return value
}

func stateInts(state map[string]any, key string) []int {
	value, ok := state[key].([]int)
	if !ok || value == nil {
		return nil
	}
	out := make([]int, len(value))
	copy(out, value)
	return out
}

func stateDeleting(state map[string]any) map[int]bool {
	value, ok := state["deleting"].(map[int]bool)
	if !ok || value == nil {
		return map[int]bool{}
	}
	out := make(map[int]bool, len(value))
	for k, v := range value {
		out[k] = v
	}
	return out
}

func initBenchmarkList(size int) []int {
	items := make([]int, size)
	for i := range items {
		items[i] = i + 1
	}
	return items
}

func itoa(value int) string {
	return strconv.Itoa(value)
}

func main() {
	root := js.Global().Get("document").Call("getElementById", "root")
	app := &App{}
	goact.MountClass(app, nil, root)
	select {}
}
