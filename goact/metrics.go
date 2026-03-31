package goact

type RenderMetrics struct {
	CreateDOM int
	Patched   int
}

var renderMetrics RenderMetrics

func resetRenderMetrics() {
	renderMetrics = RenderMetrics{}
}

func noteCreateDOM() {
	renderMetrics.CreateDOM++
}

func notePatched() {
	renderMetrics.Patched++
}

func GetRenderMetrics() RenderMetrics {
	return renderMetrics
}
