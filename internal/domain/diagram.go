package domain

import "fmt"

// Diagram is an editable, static drawing. It contains neither renderer
// objects nor external assets. Positions are cells on a small layout grid.
type Diagram struct {
	Title string        `json:"title"`
	Nodes []DiagramNode `json:"nodes"`
	Edges []DiagramEdge `json:"edges"`
}

type DiagramNode struct {
	ID    string     `json:"id"`
	Label string     `json:"label"`
	Shape string     `json:"shape"`
	Color StoryColor `json:"color"`
	Col   int        `json:"col"`
	Row   int        `json:"row"`
}

type DiagramEdge struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Label string `json:"label,omitempty"`
}

func (d Diagram) Validate() error {
	if !validStoryText(d.Title, 36, true) || len(d.Nodes) < 1 || len(d.Nodes) > 18 || len(d.Edges) > 28 {
		return fmt.Errorf("need a title, 1–18 nodes and at most 28 edges")
	}
	ids := make(map[string]bool, len(d.Nodes))
	cells := make(map[[2]int]bool, len(d.Nodes))
	for i, n := range d.Nodes {
		if !validStoryID(n.ID) || !validStoryText(n.Label, 24, true) || n.Color.Hex() == "" ||
			n.Col < 0 || n.Col > 5 || n.Row < 0 || n.Row > 7 {
			return fmt.Errorf("node %d needs an id, short label, palette color and valid cell", i+1)
		}
		switch n.Shape {
		case "box", "ellipse", "diamond":
		default:
			return fmt.Errorf("node %d has an unsupported shape", i+1)
		}
		cell := [2]int{n.Col, n.Row}
		if ids[n.ID] || cells[cell] {
			return fmt.Errorf("node %d repeats an id or cell", i+1)
		}
		ids[n.ID], cells[cell] = true, true
	}
	seen := make(map[[2]string]bool, len(d.Edges))
	for i, e := range d.Edges {
		pair := [2]string{e.From, e.To}
		if !ids[e.From] || !ids[e.To] || e.From == e.To || seen[pair] || !validStoryText(e.Label, 14, false) {
			return fmt.Errorf("edge %d needs two different known nodes and a short optional label", i+1)
		}
		seen[pair] = true
	}
	return nil
}
