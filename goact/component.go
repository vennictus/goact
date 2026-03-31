package goact

type State = map[string]any

type ClassComponent interface {
	Init(props Props)
	Render() VNode
	DidMount()
	DidUpdate(prevProps Props, prevState State)
	WillUnmount()
	base() *BaseComponent
}

type BaseComponent struct {
	Props      Props
	State      State
	domNode    DOMNode
	rerenderFn func() VNode
	didUpdate  func(prevProps Props, prevState State)
}

func (b *BaseComponent) Init(props Props) {
	b.Props = cloneProps(props)
	b.State = State{}
	b.domNode = invalidDOMNode()
}

func (b *BaseComponent) Render() VNode {
	return T("")
}

func (b *BaseComponent) DidMount() {}

func (b *BaseComponent) DidUpdate(prevProps Props, prevState State) {}

func (b *BaseComponent) WillUnmount() {}

func (b *BaseComponent) base() *BaseComponent {
	return b
}

func (b *BaseComponent) SetState(updater func(State) State) {
	if updater == nil {
		return
	}

	prevState := cloneState(b.State)
	nextState := updater(cloneState(b.State))
	if nextState == nil {
		nextState = State{}
	}
	b.State = cloneState(nextState)

	if b.rerenderFn != nil && isDOMNodeValid(b.domNode) {
		resetRenderMetrics()
		newVNode := b.rerenderFn()
		b.domNode = Patch(b.domNode, newVNode)
		if b.didUpdate != nil {
			b.didUpdate(cloneProps(b.Props), prevState)
		}
	}
}

func MountClass(comp ClassComponent, props Props, parent DOMNode) {
	comp.Init(props)
	b := comp.base()
	b.rerenderFn = func() VNode {
		return comp.Render()
	}
	b.didUpdate = comp.DidUpdate

	rendered := comp.Render()
	resetRenderMetrics()
	dom := createDOM(rendered)
	appendChild(parent, dom)
	b.domNode = dom
	comp.DidMount()
}
