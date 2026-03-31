//go:build !js

package goact

type DOMNode struct{}

func invalidDOMNode() DOMNode {
	return DOMNode{}
}

func isDOMNodeValid(node DOMNode) bool {
	return false
}

func appendChild(parent DOMNode, child DOMNode) {}
