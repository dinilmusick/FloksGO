package floksgo

type CanvasNode struct {
	ID            string
	X, Y, W, H    float64
}

func (n CanvasNode) Contains(px, py float64) bool {
	return px >= n.X && px <= n.X+n.W && py >= n.Y && py <= n.Y+n.H
}

type FloksRuntime struct {
	panels map[string]string
	nodes  map[string]CanvasNode
	panX   float64
	panY   float64
}

func NewFloksRuntime() *FloksRuntime {
	return &FloksRuntime{panels: map[string]string{}, nodes: map[string]CanvasNode{}}
}

func (f *FloksRuntime) MountPanel(id, title string)       { f.panels[id] = title }
func (f *FloksRuntime) PanelCount() int                   { return len(f.panels) }
func (f *FloksRuntime) AddNode(n CanvasNode)              { f.nodes[n.ID] = n }
func (f *FloksRuntime) MoveNode(id string, x, y float64) bool {
	n, ok := f.nodes[id]
	if !ok {
		return false
	}
	n.X, n.Y = x, y
	f.nodes[id] = n
	return true
}
func (f *FloksRuntime) HitTest(px, py float64) string {
	for _, n := range f.nodes {
		if n.Contains(px, py) {
			return n.ID
		}
	}
	return ""
}
func (f *FloksRuntime) Pan(dx, dy float64) { f.panX += dx; f.panY += dy }
func (f *FloksRuntime) Viewport() (float64, float64) { return f.panX, f.panY }
