//go:build !js

package goact

func Render(vnode VNode, parent DOMNode) {}

func createDOM(vnode VNode) DOMNode {
	return DOMNode{}
}

func applyProps(el DOMNode, props Props) {}

func applyProp(el DOMNode, key string, value any) {}
