package goact

func cloneChildren(children []VNode) []VNode {
	if len(children) == 0 {
		return nil
	}
	out := make([]VNode, len(children))
	copy(out, children)
	return out
}

func cloneProps(props Props) Props {
	if props == nil {
		return Props{}
	}
	out := make(Props, len(props))
	for k, v := range props {
		switch tv := v.(type) {
		case map[string]string:
			cp := make(map[string]string, len(tv))
			for sk, sv := range tv {
				cp[sk] = sv
			}
			out[k] = cp
		case []VNode:
			out[k] = cloneChildren(tv)
		default:
			out[k] = v
		}
	}
	return out
}

func cloneState(state State) State {
	if state == nil {
		return State{}
	}
	out := make(State, len(state))
	for k, v := range state {
		switch tv := v.(type) {
		case Props:
			out[k] = cloneProps(tv)
		case map[string]string:
			cp := make(map[string]string, len(tv))
			for sk, sv := range tv {
				cp[sk] = sv
			}
			out[k] = cp
		case []VNode:
			out[k] = cloneChildren(tv)
		default:
			out[k] = v
		}
	}
	return out
}
