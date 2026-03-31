//go:build js && wasm

package goact

import (
	"fmt"
	"strings"
	"syscall/js"
)

func Render(vnode VNode, parent DOMNode) {
	if !isDOMNodeValid(parent) {
		return
	}
	resetRenderMetrics()
	clearNode(parent)
	parent.Set("innerHTML", "")
	parent.Call("appendChild", createDOM(vnode))
}

func createDOM(vnode VNode) DOMNode {
	noteCreateDOM()
	document := js.Global().Get("document")

	switch vnode.Type {
	case TextNode:
		return document.Call("createTextNode", vnode.Text)
	case ComponentNode:
		if vnode.Component == nil {
			return document.Call("createTextNode", "")
		}
		return createDOM(vnode.Component(vnode.Props))
	case ElementNode:
		el := document.Call("createElement", vnode.Tag)
		id := assignID(el)
		if key, ok := vnode.Props["key"]; ok {
			js.Global().Get("console").Call("log", fmt.Sprintf("createDOM <%s key=%v id=%d>", vnode.Tag, key, id))
		}
		applyProps(el, vnode.Props)
		for _, child := range vnode.Children {
			el.Call("appendChild", createDOM(child))
		}
		storeCachedChildren(id, vnode.Children)
		storeCachedProps(id, vnode.Props)
		return el
	default:
		return document.Call("createTextNode", "")
	}
}

func applyProps(el DOMNode, props Props) {
	for key, value := range cloneProps(props) {
		applyProp(el, key, value)
	}
}

func applyProp(el DOMNode, key string, value any) {
	switch {
	case key == "key":
		return
	case key == "className":
		el.Set("className", fmt.Sprintf("%v", value))
		return
	case key == "style":
		styleMap, ok := value.(map[string]string)
		if !ok {
			return
		}
		style := el.Get("style")
		for styleKey, styleValue := range styleMap {
			style.Set(styleKey, styleValue)
		}
		return
	case strings.HasPrefix(key, "on") && len(key) > 2:
		handler, ok := value.(func(js.Value))
		if !ok {
			return
		}
		registerEventListener(el, eventNameFromProp(key), handler)
		return
	default:
		el.Set(key, fmt.Sprintf("%v", value))
	}
}

func eventNameFromProp(prop string) string {
	name := strings.TrimPrefix(prop, "on")
	if name == "" {
		return ""
	}
	return strings.ToLower(name[:1]) + name[1:]
}
