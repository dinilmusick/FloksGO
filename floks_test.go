package floksgo

import "testing"

func TestFloksGO(t *testing.T) {
	rt := NewFloksRuntime()
	rt.MountPanel("nav", "Navigation")
	if rt.PanelCount() != 1 {
		t.Fatal("MountPanel failed")
	}
	rt.AddNode(CanvasNode{ID: "n1", X: 10, Y: 20, W: 100, H: 50})
	if rt.HitTest(50, 40) != "n1" {
		t.Fatal("HitTest failed")
	}
	if !rt.MoveNode("n1", 300, 300) || rt.HitTest(50, 40) != "" {
		t.Fatal("MoveNode failed")
	}
	rt.Pan(15, -5)
	if px, py := rt.Viewport(); px != 15 || py != -5 {
		t.Fatal("Pan failed")
	}
}
