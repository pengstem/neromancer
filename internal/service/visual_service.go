package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/store"
)

// ErrVisualNotReady means the real drawing service is not connected yet.
var ErrVisualNotReady = errors.New("还没接上")

// ErrVisualCanceled means the user stopped a drawing before it finished.
var ErrVisualCanceled = errors.New("已经停了")

// VisualOptions carries the small extras for one drawing request.
// NotifyTask is called with the task id before the wait, so the page can stop it.
type VisualOptions struct {
	NotifyTask func(taskID string)
}

// VisualService draws and revises pieces.
// The page talks only to this. A later adapter can do the real request.
type VisualService interface {
	Generate(ctx context.Context, prompt string, opt VisualOptions) (domain.VisualArtifact, error)
	Revise(ctx context.Context, artifactID string, version int, instruction string, opt VisualOptions) (domain.VisualArtifact, error)
	Get(artifactID string) (domain.VisualArtifact, error)
	Versions(artifactID string) ([]domain.VisualVersion, error)
	UseVersion(artifactID string, version int) (domain.VisualArtifact, error)
	List() ([]domain.VisualArtifact, error)
	Cancel(taskID string) error
}

// HttpVisualService is the empty seat for a real backend.
// Every call says it is not connected yet.
type HttpVisualService struct{}

// NewHttpVisualService returns the not-yet-connected adapter.
func NewHttpVisualService() *HttpVisualService { return &HttpVisualService{} }

func (HttpVisualService) Generate(context.Context, string, VisualOptions) (domain.VisualArtifact, error) {
	return domain.VisualArtifact{}, ErrVisualNotReady
}
func (HttpVisualService) Revise(context.Context, string, int, string, VisualOptions) (domain.VisualArtifact, error) {
	return domain.VisualArtifact{}, ErrVisualNotReady
}
func (HttpVisualService) Get(string) (domain.VisualArtifact, error) {
	return domain.VisualArtifact{}, ErrVisualNotReady
}
func (HttpVisualService) Versions(string) ([]domain.VisualVersion, error) {
	return nil, ErrVisualNotReady
}
func (HttpVisualService) UseVersion(string, int) (domain.VisualArtifact, error) {
	return domain.VisualArtifact{}, ErrVisualNotReady
}
func (HttpVisualService) List() ([]domain.VisualArtifact, error) {
	return nil, ErrVisualNotReady
}
func (HttpVisualService) Cancel(string) error { return ErrVisualNotReady }

// MockVisualService serves two prepared pieces: a tulip vase, and a lesson.
// Nothing here is saved into the inspiration vault.
type MockVisualService struct {
	Delay time.Duration

	mu     sync.Mutex
	seq    int
	loaded bool
	store  *store.Store
	arts   map[string]domain.VisualArtifact
	stops  map[string]context.CancelFunc
}

// KeepIn remembers every look in the vault, apart from the inspiration notes.
func (m *MockVisualService) KeepIn(st *store.Store) {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.store = st
	m.loaded = false
	m.mu.Unlock()
}

// NewMockVisualService returns the prepared-picture adapter.
// It waits a little so the page can show "正在画".
func NewMockVisualService() *MockVisualService {
	return &MockVisualService{
		Delay: 450 * time.Millisecond,
		arts:  map[string]domain.VisualArtifact{},
		stops: map[string]context.CancelFunc{},
	}
}

// Generate makes a new piece from a sentence.
func (m *MockVisualService) Generate(ctx context.Context, prompt string, opt VisualOptions) (domain.VisualArtifact, error) {
	if err := m.wait(ctx, opt); err != nil {
		return domain.VisualArtifact{Status: domain.VisualCanceled}, err
	}
	version, title, err := versionFromPrompt(strings.TrimSpace(prompt), 1)
	if err != nil {
		return domain.VisualArtifact{}, err
	}
	m.load()
	art := domain.VisualArtifact{
		ID:       m.nextID("art"),
		Title:    title,
		Kind:     version.Kind,
		Status:   domain.VisualReady,
		Current:  1,
		Versions: []domain.VisualVersion{version},
	}
	return m.put(art), nil
}

// Revise changes one existing look and keeps the older looks.
func (m *MockVisualService) Revise(ctx context.Context, artifactID string, version int, instruction string, opt VisualOptions) (domain.VisualArtifact, error) {
	if err := m.wait(ctx, opt); err != nil {
		return domain.VisualArtifact{Status: domain.VisualCanceled}, err
	}
	instruction = strings.TrimSpace(instruction)
	if instruction == "" {
		return domain.VisualArtifact{}, errors.New("先说一句想怎么改")
	}
	if strings.Contains(instruction, "失败") {
		return domain.VisualArtifact{}, errors.New("这句没画出来")
	}
	m.load()
	m.mu.Lock()
	art, ok := m.arts[artifactID]
	if ok {
		var base domain.VisualVersion
		base, ok = art.Version(version)
		if ok {
			next := reviseVersion(base, instruction, len(art.Versions)+1)
			art.Versions = append(art.Versions, next)
			art.Current = next.Number
			art.Kind = next.Kind
			art.Status = domain.VisualReady
			art.Error = ""
		}
	}
	m.mu.Unlock()
	if !ok {
		if art.ID == "" {
			return domain.VisualArtifact{}, errors.New("没有这张图")
		}
		return domain.VisualArtifact{}, errors.New("没有这一版")
	}
	return m.put(art), nil
}

// Get returns one piece.
func (m *MockVisualService) Get(artifactID string) (domain.VisualArtifact, error) {
	m.load()
	m.mu.Lock()
	defer m.mu.Unlock()
	art, ok := m.arts[artifactID]
	if !ok {
		return domain.VisualArtifact{}, errors.New("没有这张图")
	}
	return cloneArtifact(art), nil
}

// Versions lists every look, oldest first.
func (m *MockVisualService) Versions(artifactID string) ([]domain.VisualVersion, error) {
	art, err := m.Get(artifactID)
	if err != nil {
		return nil, err
	}
	return art.Versions, nil
}

// UseVersion points the piece at an older or newer look without deleting the others.
func (m *MockVisualService) UseVersion(artifactID string, version int) (domain.VisualArtifact, error) {
	m.load()
	m.mu.Lock()
	art, ok := m.arts[artifactID]
	if ok {
		if _, found := art.Version(version); !found {
			ok = false
			art = domain.VisualArtifact{ID: artifactID}
		} else {
			art.Current = version
			art.Status = domain.VisualReady
		}
	}
	m.mu.Unlock()
	if !ok {
		if art.ID == "" {
			return domain.VisualArtifact{}, errors.New("没有这张图")
		}
		return domain.VisualArtifact{}, errors.New("没有这一版")
	}
	return m.put(art), nil
}

// List returns pieces, most recently touched first.
func (m *MockVisualService) List() ([]domain.VisualArtifact, error) {
	m.load()
	m.mu.Lock()
	defer m.mu.Unlock()
	out := make([]domain.VisualArtifact, 0, len(m.arts))
	for _, art := range m.arts {
		out = append(out, cloneArtifact(art))
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].UpdatedAt.After(out[j].UpdatedAt)
	})
	return out, nil
}

// Cancel stops a drawing that is still waiting.
func (m *MockVisualService) Cancel(taskID string) error {
	m.mu.Lock()
	stop := m.stops[taskID]
	m.mu.Unlock()
	if stop == nil {
		return errors.New("这张图已经画完了")
	}
	stop()
	return nil
}

func (m *MockVisualService) wait(ctx context.Context, opt VisualOptions) error {
	if ctx == nil {
		ctx = context.Background()
	}
	taskCtx, stop := context.WithCancel(ctx)
	taskID := m.nextID("task")
	m.mu.Lock()
	m.stops[taskID] = stop
	m.mu.Unlock()
	defer func() {
		stop()
		m.mu.Lock()
		delete(m.stops, taskID)
		m.mu.Unlock()
	}()
	if opt.NotifyTask != nil {
		opt.NotifyTask(taskID)
	}
	if m.Delay <= 0 {
		select {
		case <-taskCtx.Done():
			return ErrVisualCanceled
		default:
			return nil
		}
	}
	timer := time.NewTimer(m.Delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-taskCtx.Done():
		return ErrVisualCanceled
	}
}

func (m *MockVisualService) put(art domain.VisualArtifact) domain.VisualArtifact {
	art.UpdatedAt = time.Now()
	m.mu.Lock()
	m.arts[art.ID] = art
	st := m.store
	m.mu.Unlock()
	if st != nil {
		_ = st.UpsertVisual(art)
	}
	return cloneArtifact(art)
}

func (m *MockVisualService) load() {
	m.mu.Lock()
	if m.loaded || m.store == nil {
		m.mu.Unlock()
		return
	}
	st := m.store
	m.loaded = true
	m.mu.Unlock()
	arts, err := st.ListVisuals()
	if err != nil {
		return
	}
	m.mu.Lock()
	for _, art := range arts {
		if _, ok := m.arts[art.ID]; !ok {
			m.arts[art.ID] = art
		}
		noteSeq(&m.seq, art.ID)
	}
	m.mu.Unlock()
}

func noteSeq(seq *int, id string) {
	i := strings.LastIndex(id, "_")
	if i < 0 {
		return
	}
	n, err := strconv.Atoi(id[i+1:])
	if err == nil && n > *seq {
		*seq = n
	}
}

func (m *MockVisualService) nextID(prefix string) string {
	m.mu.Lock()
	m.seq++
	n := m.seq
	m.mu.Unlock()
	return fmt.Sprintf("%s_%d", prefix, n)
}

func versionFromPrompt(prompt string, number int) (domain.VisualVersion, string, error) {
	if prompt == "" {
		return domain.VisualVersion{}, "", errors.New("先说一句想看的")
	}
	if strings.Contains(prompt, "失败") {
		return domain.VisualVersion{}, "", errors.New("这句没画出来")
	}
	if strings.Contains(prompt, "花瓶") || strings.Contains(prompt, "郁金香") {
		scene := domain.SketchScene{Vase: "钴蓝", Tulips: 3}
		if strings.Contains(prompt, "琥珀") || strings.Contains(prompt, "黄") {
			scene.Vase = "琥珀"
		}
		scene.Note = sketchNote(scene)
		return domain.VisualVersion{
			Number: number, Instruction: prompt, Kind: domain.VisualSketch, Sketch: scene,
		}, "郁金香花瓶", nil
	}
	if strings.Contains(prompt, "卷积") || strings.Contains(prompt, "空洞") {
		return domain.VisualVersion{
			Number: number, Instruction: prompt, Kind: domain.VisualLesson,
			Script: domain.LessonDilate, Frames: dilateFrames(1, false),
		}, "空洞卷积", nil
	}
	if strings.Contains(prompt, "排列") || strings.Contains(prompt, "DFS") || strings.Contains(prompt, "深度") {
		return domain.VisualVersion{
			Number: number, Instruction: prompt, Kind: domain.VisualLesson,
			Script: domain.LessonPermute, Frames: permuteFrames([]string{"1", "2", "3"}),
		}, "全排列", nil
	}
	return domain.VisualVersion{}, "", errors.New("这句我还对不上。可以说花瓶，或者排列")
}

func reviseVersion(base domain.VisualVersion, instruction string, number int) domain.VisualVersion {
	next := base
	next.Number = number
	next.Parent = base.Number
	next.Instruction = instruction
	switch base.Kind {
	case domain.VisualSketch:
		next.Sketch = reviseSketch(base.Sketch, instruction)
		next.Frames = nil
	default:
		next.Frames = reviseLesson(base, instruction)
		next.Sketch = domain.SketchScene{}
	}
	return next
}

func reviseSketch(base domain.SketchScene, instruction string) domain.SketchScene {
	next := base
	switch {
	case strings.Contains(instruction, "琥珀") || strings.Contains(instruction, "黄"):
		next.Vase = "琥珀"
	case strings.Contains(instruction, "蓝"):
		next.Vase = "钴蓝"
	}
	switch {
	case strings.Contains(instruction, "五") || strings.Contains(instruction, "5"):
		next.Tulips = 5
	case strings.Contains(instruction, "一朵"):
		next.Tulips = 1
	case strings.Contains(instruction, "多"):
		next.Tulips = base.Tulips + 2
		if next.Tulips > 7 {
			next.Tulips = 7
		}
	}
	if next.Vase == base.Vase && next.Tulips == base.Tulips {
		if base.Vase == "钴蓝" {
			next.Vase = "琥珀"
			next.Tulips = 5
		} else {
			next.Vase = "钴蓝"
			next.Tulips = 3
		}
	}
	if next.Tulips < 1 {
		next.Tulips = 1
	}
	next.Note = sketchNote(next)
	return next
}

func sketchNote(scene domain.SketchScene) string {
	return scene.Vase + "花瓶，" + tulipWord(scene.Tulips) + "郁金香"
}

func tulipWord(n int) string {
	words := []string{"零朵", "一朵", "两朵", "三朵", "四朵", "五朵", "六朵", "七朵"}
	if n >= 0 && n < len(words) {
		return words[n]
	}
	return fmt.Sprintf("%d朵", n)
}

func reviseLesson(base domain.VisualVersion, instruction string) []domain.LessonFrame {
	if base.Script == domain.LessonDilate || strings.Contains(instruction, "卷积") || strings.Contains(instruction, "空洞") {
		rate := 1
		amber := false
		if strings.Contains(instruction, "空") || strings.Contains(instruction, "大") {
			rate = 2
		}
		if strings.Contains(instruction, "黄") || strings.Contains(instruction, "琥珀") {
			amber = true
		}
		frames := dilateFrames(rate, amber)
		if sameFrames(frames, base.Frames) {
			frames = dilateFrames(2, !amber)
		}
		return frames
	}
	labels := []string{"1", "2", "3"}
	if strings.Contains(instruction, "字母") || strings.Contains(instruction, "ABC") || strings.Contains(instruction, "A") {
		labels = []string{"A", "B", "C"}
	}
	frames := permuteFrames(labels)
	if strings.Contains(instruction, "短") || strings.Contains(instruction, "第一条") {
		if len(frames) > 4 {
			frames = frames[:4]
		}
	}
	if sameFrames(frames, base.Frames) {
		if len(labels) > 0 && labels[0] == "1" {
			frames = permuteFrames([]string{"A", "B", "C"})
		} else {
			frames = permuteFrames([]string{"1", "2", "3"})
		}
	}
	return frames
}

func sameFrames(a, b []domain.LessonFrame) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Caption != b[i].Caption || a[i].Amber != b[i].Amber || len(a[i].On) != len(b[i].On) {
			return false
		}
	}
	return true
}

func permuteFrames(labels []string) []domain.LessonFrame {
	a, b, c := labels[0], labels[1], labels[2]
	return []domain.LessonFrame{
		{Caption: "从空序列开始，三个都还在旁边", Left: []string{a, b, c}},
		{Caption: "先拿走 " + a, Path: []string{a}, Left: []string{b, c}},
		{Caption: "再拿走 " + b, Path: []string{a, b}, Left: []string{c}},
		{Caption: "得到第一条完整排列 " + a + b + c, Path: []string{a, b, c}, Done: true},
		{Caption: "退回一步，换拿 " + c, Path: []string{a, c}, Left: []string{b}},
		{Caption: "得到另一条完整排列 " + a + c + b, Path: []string{a, c, b}, Done: true},
	}
}

func dilateFrames(rate int, amber bool) []domain.LessonFrame {
	tight := gridOn(5, func(r, col int) bool {
		return r >= 1 && r <= 3 && col >= 1 && col <= 3
	})
	wide := gridOn(5, func(r, col int) bool {
		return (r-2)%2 == 0 && (col-2)%2 == 0
	})
	if rate < 2 {
		return []domain.LessonFrame{
			{Caption: "普通卷积：核贴着中间这一块", Grid: 5, On: tight, Amber: amber},
			{Caption: "格子挨在一起，中间没有空档", Grid: 5, On: tight, Amber: amber},
		}
	}
	return []domain.LessonFrame{
		{Caption: "空洞拉开之后，核跳着采样", Grid: 5, On: wide, Amber: amber},
		{Caption: "中间空开一格，看到的范围更大", Grid: 5, On: wide, Amber: amber},
	}
}

func gridOn(n int, want func(r, c int) bool) []int {
	var on []int
	for r := 0; r < n; r++ {
		for c := 0; c < n; c++ {
			if want(r, c) {
				on = append(on, r*n+c)
			}
		}
	}
	return on
}

func cloneArtifact(in domain.VisualArtifact) domain.VisualArtifact {
	out := in
	out.Versions = append([]domain.VisualVersion(nil), in.Versions...)
	for i := range out.Versions {
		out.Versions[i].Frames = append([]domain.LessonFrame(nil), in.Versions[i].Frames...)
		for j := range out.Versions[i].Frames {
			f := &out.Versions[i].Frames[j]
			f.Path = append([]string(nil), in.Versions[i].Frames[j].Path...)
			f.Left = append([]string(nil), in.Versions[i].Frames[j].Left...)
			f.On = append([]int(nil), in.Versions[i].Frames[j].On...)
		}
	}
	return out
}
