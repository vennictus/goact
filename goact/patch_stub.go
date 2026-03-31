//go:build !js

package goact

var (
	nodeCounter int
	nodeCache   = map[int][]VNode{}
)

func assignID(el DOMNode) int {
	return 0
}

func getID(el DOMNode) (int, bool) {
	return 0, false
}

func storeCachedChildren(id int, children []VNode) {}

func getCachedChildren(id int) []VNode {
	return nil
}

func Patch(dom DOMNode, newVNode VNode) DOMNode {
	return dom
}

func patchProps(el DOMNode, newProps Props) {}

func patchChildren(parent DOMNode, newChildren []VNode) {}
