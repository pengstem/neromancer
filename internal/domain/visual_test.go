package domain

import "testing"

func TestVisualVersionLookup(t *testing.T) {
	art := VisualArtifact{
		Current: 2,
		Versions: []VisualVersion{
			{Number: 1, Sketch: SketchScene{Vase: "钴蓝", Tulips: 3}},
			{Number: 2, Sketch: SketchScene{Vase: "琥珀", Tulips: 5}},
		},
	}
	got, ok := art.CurrentVersion()
	if !ok || got.Sketch.Tulips != 5 || got.Sketch.Vase != "琥珀" {
		t.Fatalf("current look = %+v ok=%v", got.Sketch, ok)
	}
	old, ok := art.Version(1)
	if !ok || old.Sketch.Tulips != 3 {
		t.Fatalf("first look = %+v ok=%v", old.Sketch, ok)
	}
	if _, ok := art.Version(9); ok {
		t.Fatal("missing look should stay missing")
	}
}
