package service

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/pengstem/neromancer/internal/ai"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/store"
)

var ErrVisualSave = errors.New("这次没能把动画存到本机，请再试一次")

// DeepSeekVisualService composes animations and preserves the user's exact
// instructions and version history beside (not inside) their inspiration notes.
type DeepSeekVisualService struct {
	store  *store.Store
	client *ai.Client

	writes sync.Mutex // serialize read/append/save, never held across a request
	tasks  sync.Mutex
	stops  map[string]context.CancelFunc
}

func NewDeepSeekVisualService(st *store.Store, client *ai.Client) *DeepSeekVisualService {
	return &DeepSeekVisualService{store: st, client: client, stops: make(map[string]context.CancelFunc)}
}

func (s *DeepSeekVisualService) Generate(ctx context.Context, prompt string, opt VisualOptions) (domain.VisualArtifact, error) {
	if s.store == nil {
		return domain.VisualArtifact{}, ErrVisualNotReady
	}
	ctx, done := s.begin(ctx, opt)
	defer done()

	var version domain.VisualVersion
	var title string
	var err error
	if opt.Example {
		version, title, err = versionFromPrompt(visualExamplePrompt, 1)
	} else {
		version, err = s.compose(ctx, prompt, nil)
		if err == nil {
			title = version.Storyboard.Title
			version.Number = 1
		}
	}
	if err != nil {
		return domain.VisualArtifact{}, err
	}
	return s.save(ctx, domain.VisualArtifact{
		ID:       "anim_" + rand.Text(),
		Title:    title,
		Kind:     version.Kind,
		Status:   domain.VisualReady,
		Current:  1,
		Versions: []domain.VisualVersion{version},
	})
}

func (s *DeepSeekVisualService) Revise(ctx context.Context, artifactID string, version int, instruction string, opt VisualOptions) (domain.VisualArtifact, error) {
	art, err := s.Get(artifactID)
	if err != nil {
		return domain.VisualArtifact{}, err
	}
	base, ok := art.Version(version)
	if !ok {
		return domain.VisualArtifact{}, errors.New("找不到想改的那一版")
	}
	baseTitle := art.Title
	if base.Storyboard != nil {
		baseTitle = base.Storyboard.Title
	}
	ctx, done := s.begin(ctx, opt)
	defer done()
	next, err := s.compose(ctx, instruction, &ai.StoryboardReference{Title: baseTitle, Version: base})
	if err != nil {
		return domain.VisualArtifact{}, err
	}

	s.writes.Lock()
	defer s.writes.Unlock()
	// The network call can overlap another version's completion. Append to
	// the latest history, but retain the originally selected parent.
	art, err = s.Get(artifactID)
	if err != nil {
		return domain.VisualArtifact{}, err
	}
	next.Number = art.NewestNumber() + 1
	next.Parent = version
	art.Versions = append(art.Versions, next)
	art.Kind, art.Status, art.Current = next.Kind, domain.VisualReady, next.Number
	return s.save(ctx, art)
}

func (s *DeepSeekVisualService) compose(ctx context.Context, prompt string, previous *ai.StoryboardReference) (domain.VisualVersion, error) {
	if s.client == nil {
		return domain.VisualVersion{}, ai.ErrMissingAPIKey
	}
	story, err := s.client.ComposeStoryboard(ctx, prompt, previous)
	if err != nil {
		return domain.VisualVersion{}, err
	}
	return domain.VisualVersion{Kind: domain.VisualLesson, Instruction: strings.TrimSpace(prompt), Storyboard: &story}, nil
}

func (s *DeepSeekVisualService) Get(id string) (domain.VisualArtifact, error) {
	art, err := s.store.GetVisual(id)
	if errors.Is(err, store.ErrNotFound) {
		return domain.VisualArtifact{}, errors.New("找不到这个作品")
	}
	return art, err
}

func (s *DeepSeekVisualService) Versions(id string) ([]domain.VisualVersion, error) {
	art, err := s.Get(id)
	return art.Versions, err
}

func (s *DeepSeekVisualService) UseVersion(id string, number int) (domain.VisualArtifact, error) {
	s.writes.Lock()
	defer s.writes.Unlock()
	art, err := s.Get(id)
	if err != nil {
		return domain.VisualArtifact{}, err
	}
	v, ok := art.Version(number)
	if !ok {
		return domain.VisualArtifact{}, errors.New("找不到这一版")
	}
	art.Kind, art.Status, art.Current = v.Kind, domain.VisualReady, number
	return s.save(context.Background(), art)
}

func (s *DeepSeekVisualService) List() ([]domain.VisualArtifact, error) {
	return s.store.ListVisuals()
}

func (s *DeepSeekVisualService) save(ctx context.Context, art domain.VisualArtifact) (domain.VisualArtifact, error) {
	if err := ctx.Err(); err != nil {
		return domain.VisualArtifact{}, err
	}
	art.UpdatedAt = time.Now()
	if err := s.store.UpsertVisual(art); err != nil {
		return domain.VisualArtifact{}, fmt.Errorf("%w: %v", ErrVisualSave, err)
	}
	return art, nil
}

func (s *DeepSeekVisualService) begin(ctx context.Context, opt VisualOptions) (context.Context, func()) {
	if opt.NotifyTask == nil {
		return ctx, func() {}
	}
	ctx, cancel := context.WithCancel(ctx)
	id := "task_" + rand.Text()
	s.tasks.Lock()
	s.stops[id] = cancel
	s.tasks.Unlock()
	opt.NotifyTask(id)
	return ctx, func() {
		cancel()
		s.tasks.Lock()
		delete(s.stops, id)
		s.tasks.Unlock()
	}
}

func (s *DeepSeekVisualService) Cancel(id string) error {
	s.tasks.Lock()
	cancel := s.stops[id]
	s.tasks.Unlock()
	if cancel == nil {
		return errors.New("这段动画已经结束了")
	}
	cancel()
	return nil
}
