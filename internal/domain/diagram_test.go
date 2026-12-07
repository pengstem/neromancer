package domain

import (
	"encoding/json"
	"os"
	"testing"
)

func TestDiagramValidation(t *testing.T) {
	data, err := os.ReadFile("../testdata/diagram.json")
	if err != nil {
		t.Fatal(err)
	}
	makeDiagram := func(t *testing.T) Diagram {
		t.Helper()
		var d Diagram
		if err := json.Unmarshal(data, &d); err != nil {
			t.Fatal(err)
		}
		return d
	}
	if err := makeDiagram(t).Validate(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		change func(*Diagram)
	}{
		{"blank", func(d *Diagram) { d.Nodes = nil }},
		{"duplicate id", func(d *Diagram) { d.Nodes[1].ID = d.Nodes[0].ID }},
		{"overlapping cell", func(d *Diagram) { d.Nodes[1].Row = d.Nodes[0].Row }},
		{"out of bounds", func(d *Diagram) { d.Nodes[0].Col = 6 }},
		{"disallowed shape", func(d *Diagram) { d.Nodes[0].Shape = "iframe" }},
		{"missing node", func(d *Diagram) { d.Edges[0].To = "missing" }},
		{"self edge", func(d *Diagram) { d.Edges[0].To = d.Edges[0].From }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := makeDiagram(t)
			tc.change(&d)
			if err := d.Validate(); err == nil {
				t.Fatal("invalid diagram accepted")
			}
		})
	}
}
