package service

import (
	"context"

	"github.com/pengstem/neromancer/internal/ai"
	"github.com/pengstem/neromancer/internal/domain"
)

// DiagramService prepares an additive drawing, without reading the user's canvas.
type DiagramService struct{ client *ai.Client }

func NewDiagramService(client *ai.Client) *DiagramService {
	return &DiagramService{client: client}
}

func (s *DiagramService) Generate(ctx context.Context, prompt string) (domain.Diagram, error) {
	if s == nil || s.client == nil {
		return domain.Diagram{}, ai.ErrMissingAPIKey
	}
	return s.client.ComposeDiagram(ctx, prompt)
}
