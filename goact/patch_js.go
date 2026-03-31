//go:build js && wasm

package goact

import (
	"fmt"
	"strconv"
	"strings"
	"syscall/js"
)

const goactIDProp = "__goact_id__"

var (
	nodeCounter  int
	nodeCache    = map[int][]VNode{}
	propCache    = map[int]Props{}
	listenerPool = map[int]map[string]js.Func{}
)

type poolEntry struct {
	dom   DOMNode
	vnode VNode
}

func assignID(el DOMNode) int {
	if id, ok := getID(el); ok {
		return id
	}
	nodeCounter++
	el.Set(goactIDProp, nodeCounter)
	return nodeCounter
}

func getID(el DOMNode) (int, bool) {
	if !isDOMNodeValid(el) {
		return 0, false
	}
	val := el.Get(goactIDProp)
	if val.IsUndefined() || val.IsNull() {
		return 0, false
	}
	id := val.Int()
	if id <= 0 {
		return 0, false
	}
	return id, true
}

func storeCachedChildren(id int, children []VNode) {
	nodeCache[id] = cloneChildren(children)
}

func getCachedChildren(id int) []VNode {
	return cloneChildren(nodeCache[id])
}

func storeCachedProps(id int, props Props) {
	propCache[id] = cloneProps(props)
}

func getCachedProps(id int) Props {
	return cloneProps(propCache[id])
}

func Patch(dom DOMNode, newVNode VNode) DOMNode {
	if !isDOMNodeValid(dom) {
		return createDOM(newVNode)
	}

	switch newVNode.Type {
	case TextNode:
		if dom.Get("nodeType").Int() == 3 {
			if dom.Get("textContent").String() != newVNode.Text {
				dom.Set("textContent", newVNode.Text)
			}
			notePatched()
			return dom
		}
		return replaceNode(dom, createDOM(newVNode))
	case ComponentNode:
		if newVNode.Component == nil {
			return replaceNode(dom, createDOM(T("")))
		}
		return Patch(dom, newVNode.Component(newVNode.Props))
	case ElementNode:
		if dom.Get("nodeType").Int() != 1 {
			return replaceNode(dom, createDOM(newVNode))
		}
		if !strings.EqualFold(dom.Get("nodeName").String(), newVNode.Tag) {
			return replaceNode(dom, createDOM(newVNode))
		}

		notePatched()
		assignID(dom)
		patchProps(dom, newVNode.Props)
		patchChildren(dom, newVNode.Children)
		if id, ok := getID(dom); ok {
			storeCachedChildren(id, newVNode.Children)
		}
		return dom
	default:
		return dom
	}
}

func patchProps(el DOMNode, newProps Props) {
	id := assignID(el)
	oldProps := getCachedProps(id)
	newProps = cloneProps(newProps)

	for key, oldValue := range oldProps {
		if _, ok := newProps[key]; !ok {
			removeProp(el, key, oldValue)
		}
	}

	for key, value := range newProps {
		applyProp(el, key, value)
	}

	storeCachedProps(id, newProps)
}

func patchChildren(parent DOMNode, newChildren []VNode) {
	id := assignID(parent)
	oldChildren := getCachedChildren(id)
	pool := map[string]poolEntry{}

	childNodes := parent.Get("childNodes")
	limit := len(oldChildren)
	if childNodes.Length() < limit {
		limit = childNodes.Length()
	}

	for i := 0; i < limit; i++ {
		oldVNode := oldChildren[i]
		pool[vkey(oldVNode, i)] = poolEntry{
			dom:   childNodes.Index(i),
			vnode: oldVNode,
		}
	}

	nextNodes := make([]DOMNode, 0, len(newChildren))

	for i, newChild := range newChildren {
		key := vkey(newChild, i)
		entry, ok := pool[key]
		if ok {
			delete(pool, key)
			nextNodes = append(nextNodes, Patch(entry.dom, newChild))
			continue
		}
		nextNodes = append(nextNodes, createDOM(newChild))
	}

	for i, node := range nextNodes {
		currentChildren := parent.Get("childNodes")
		if i >= currentChildren.Length() {
			parent.Call("appendChild", node)
			continue
		}
		current := currentChildren.Index(i)
		if current.Equal(node) {
			continue
		}
		parent.Call("insertBefore", node, current)
	}

	for _, leftover := range pool {
		parentNode := leftover.dom.Get("parentNode")
		if isDOMNodeValid(parentNode) && parentNode.Equal(parent) {
			parent.Call("removeChild", leftover.dom)
		}
		cleanupNode(leftover.dom)
	}

	storeCachedChildren(id, newChildren)
}

func vkey(vnode VNode, index int) string {
	if vnode.Props != nil {
		if key, ok := vnode.Props["key"]; ok {
			return fmt.Sprintf("%v", key)
		}
	}
	return "$" + strconv.Itoa(index)
}

func replaceNode(oldNode DOMNode, newNode DOMNode) DOMNode {
	parent := oldNode.Get("parentNode")
	if isDOMNodeValid(parent) {
		parent.Call("replaceChild", newNode, oldNode)
	}
	cleanupNode(oldNode)
	return newNode
}

func removeProp(el DOMNode, key string, oldValue any) {
	switch {
	case key == "key":
		return
	case key == "className":
		el.Set("className", "")
		return
	case key == "style":
		if oldStyles, ok := oldValue.(map[string]string); ok {
			style := el.Get("style")
			for styleKey := range oldStyles {
				style.Set(styleKey, "")
			}
			return
		}
		el.Get("style").Set("cssText", "")
		return
	case strings.HasPrefix(key, "on") && len(key) > 2:
		removeEventListener(el, eventNameFromProp(key))
		return
	default:
		el.Call("removeAttribute", key)
		el.Set(key, "")
	}
}

func registerEventListener(el DOMNode, eventName string, handler func(js.Value)) {
	if eventName == "" || handler == nil {
		return
	}
	id := assignID(el)

	if _, ok := listenerPool[id]; !ok {
		listenerPool[id] = map[string]js.Func{}
	}
	if prev, ok := listenerPool[id][eventName]; ok {
		el.Call("removeEventListener", eventName, prev)
		prev.Release()
	}

	callback := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) > 0 {
			handler(args[0])
		} else {
			handler(js.Undefined())
		}
		return nil
	})

	el.Call("addEventListener", eventName, callback)
	listenerPool[id][eventName] = callback
}

func removeEventListener(el DOMNode, eventName string) {
	id, ok := getID(el)
	if !ok {
		return
	}
	events, ok := listenerPool[id]
	if !ok {
		return
	}

	if fn, ok := events[eventName]; ok {
		el.Call("removeEventListener", eventName, fn)
		fn.Release()
		delete(events, eventName)
	}
	if len(events) == 0 {
		delete(listenerPool, id)
	}
}

func clearNode(parent DOMNode) {
	children := parent.Get("childNodes")
	if children.IsUndefined() || children.IsNull() {
		return
	}
	list := make([]DOMNode, 0, children.Length())
	for i := 0; i < children.Length(); i++ {
		list = append(list, children.Index(i))
	}
	for _, child := range list {
		cleanupNode(child)
	}
}

func cleanupNode(node DOMNode) {
	if !isDOMNodeValid(node) {
		return
	}

	children := node.Get("childNodes")
	if children.Truthy() {
		list := make([]DOMNode, 0, children.Length())
		for i := 0; i < children.Length(); i++ {
			list = append(list, children.Index(i))
		}
		for _, child := range list {
			cleanupNode(child)
		}
	}

	if node.Get("nodeType").Int() != 1 {
		return
	}

	id, ok := getID(node)
	if !ok {
		return
	}

	if handlers, ok := listenerPool[id]; ok {
		for eventName, fn := range handlers {
			node.Call("removeEventListener", eventName, fn)
			fn.Release()
		}
		delete(listenerPool, id)
	}

	delete(nodeCache, id)
	delete(propCache, id)
	node.Set(goactIDProp, js.Undefined())
}

func removeAllChildren(parent DOMNode) {
	for {
		first := parent.Get("firstChild")
		if first.IsNull() || first.IsUndefined() {
			return
		}
		parent.Call("removeChild", first)
	}
}
