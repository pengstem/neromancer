package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/store"
)

func TestMockVaseReviseKeepsTheOlderLook(t *testing.T) {
	m := NewMockVisualService()
	m.Delay = 0
	art, err := m.Generate(context.Background(), "画一个蓝色花瓶，插着郁金香", VisualOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if art.Title != "郁金香花瓶" || art.Versions[0].Sketch.Note != "钴蓝花瓶，三朵郁金香" {
		t.Fatalf("first look = %+v", art.Versions[0].Sketch)
	}
	revised, err := m.Revise(context.Background(), art.ID, 1, "换成琥珀色，画五朵", VisualOptions{})
	if err != nil {
		t.Fatal(err)
	}
	cur, ok := revised.CurrentVersion()
	if !ok || cur.Sketch.Note != "琥珀花瓶，五朵郁金香" {
		t.Fatalf("revised look = %+v", cur.Sketch)
	}
	back, err := m.UseVersion(art.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	shown, _ := back.CurrentVersion()
	if shown.Sketch.Tulips != 3 || shown.Sketch.Vase != "钴蓝" {
		t.Fatalf("rollback = %+v", shown.Sketch)
	}
	versions, err := m.Versions(art.ID)
	if err != nil || len(versions) != 2 {
		t.Fatalf("versions = %d err=%v", len(versions), err)
	}
	fromOld, err := m.Revise(context.Background(), art.ID, 1, "再多两朵", VisualOptions{})
	if err != nil {
		t.Fatal(err)
	}
	third, _ := fromOld.CurrentVersion()
	if third.Sketch.Vase != "钴蓝" || third.Sketch.Tulips != 5 || third.Parent != 1 {
		t.Fatalf("revise from the first look = %+v", third)
	}
}

func TestMockLessonAndFailure(t *testing.T) {
	m := NewMockVisualService()
	m.Delay = 0
	art, err := m.Generate(context.Background(), "演示一下全排列", VisualOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if art.Kind != domain.VisualLesson || len(art.Versions[0].Frames) != 6 {
		t.Fatalf("lesson = %+v", art.Versions[0])
	}
	if art.Versions[0].Frames[0].Caption != "从空序列开始，三个都还在旁边" {
		t.Fatal(art.Versions[0].Frames[0].Caption)
	}
	letters, err := m.Revise(context.Background(), art.ID, 1, "改成字母", VisualOptions{})
	if err != nil {
		t.Fatal(err)
	}
	step, _ := letters.CurrentVersion()
	if step.Frames[1].Caption != "先拿走 A" {
		t.Fatal(step.Frames[1].Caption)
	}
	if _, err := m.Generate(context.Background(), "这次失败", VisualOptions{}); err == nil || err.Error() != "这句没画出来" {
		t.Fatal(err)
	}
	var http HttpVisualService
	if _, err := http.Generate(context.Background(), "花瓶", VisualOptions{}); !errors.Is(err, ErrVisualNotReady) {
		t.Fatal(err)
	}
}

func TestMockCancelStopsTheWait(t *testing.T) {
	m := NewMockVisualService()
	m.Delay = time.Second
	task := make(chan string, 1)
	done := make(chan error, 1)
	go func() {
		_, err := m.Generate(context.Background(), "蓝色花瓶和郁金香", VisualOptions{
			NotifyTask: func(id string) { task <- id },
		})
		done <- err
	}()
	id := <-task
	if err := m.Cancel(id); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, ErrVisualCanceled) {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("cancel did not stop the drawing")
	}
	if _, err := m.Get("art_1"); err == nil {
		t.Fatal("a canceled drawing should not leave a piece")
	}
}

func TestWorkbenchHistorySurvivesInTheVault(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	first := NewMockVisualService()
	first.Delay = 0
	first.KeepIn(st)
	art, err := first.Generate(context.Background(), "蓝色花瓶和郁金香", VisualOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Revise(context.Background(), art.ID, 1, "换成琥珀色，画五朵", VisualOptions{}); err != nil {
		t.Fatal(err)
	}
	if _, err := first.UseVersion(art.ID, 1); err != nil {
		t.Fatal(err)
	}

	again := NewMockVisualService()
	again.KeepIn(st)
	got, err := again.Get(art.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Current != 1 || got.NewestNumber() != 2 {
		t.Fatalf("kept head=%d newest=%d", got.Current, got.NewestNumber())
	}
	shown, _ := got.CurrentVersion()
	if shown.Sketch.Note != "钴蓝花瓶，三朵郁金香" {
		t.Fatal(shown.Sketch.Note)
	}
	if got.Versions[1].Parent != 1 {
		t.Fatalf("second look parent = %d", got.Versions[1].Parent)
	}
}
