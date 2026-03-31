//go:build js && wasm

package goact

import "syscall/js"

type DOMNode = js.Value

func invalidDOMNode() DOMNode {
	return js.Undefined()
}

func isDOMNodeValid(node DOMNode) bool {
	return node.Truthy() && !node.IsNull() && !node.IsUndefined()
}

func appendChild(parent DOMNode, child DOMNode) {
	parent.Call("appendChild", child)
}
