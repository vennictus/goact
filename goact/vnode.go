package goact

import "fmt"

type VNodeType int

const (
	TextNode VNodeType = iota
	ElementNode
	ComponentNode
)

type Props map[string]any

type ComponentFunc func(props Props) VNode

type VNode struct {
	Type      VNodeType
	Tag       string
	Text      string
	Props     Props
	Children  []VNode
	Component ComponentFunc
}

func H(tag string, props Props, children ...VNode) VNode {
	return VNode{
		Type:     ElementNode,
		Tag:      tag,
		Props:    cloneProps(props),
		Children: cloneChildren(children),
	}
}

func T(value any) VNode {
	return VNode{
		Type: TextNode,
		Text: fmt.Sprintf("%v", value),
	}
}

func FC(fn ComponentFunc, props Props, children ...VNode) VNode {
	normalized := cloneProps(props)
	if len(children) > 0 {
		normalized["children"] = cloneChildren(children)
	}
	return VNode{
		Type:      ComponentNode,
		Props:     normalized,
		Component: fn,
	}
}
