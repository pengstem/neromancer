package service

import (
	"bytes"
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/pengstem/neromancer/internal/ai"
	"github.com/pengstem/neromancer/internal/domain"
	"github.com/pengstem/neromancer/internal/store"
)

type treeMark struct {
	key, parent int // parent == 0 means root
	x, y        int
	color       domain.StoryColor
}

func TestRedBlackTreeAnimations(t *testing.T) {
	// The HTTP replies are hand-authored fixtures, not claims about a model's
	// algorithm correctness. The renderer is real when NEROMANCER_TEST_MANIM is set.
	for _, fixture := range redBlackStoryboards(t) {
		t.Run(fixture.name, func(t *testing.T) {
			if err := fixture.story.Validate(); err != nil {
				t.Fatal(err)
			}
			data, err := json.Marshal(fixture.story)
			if err != nil {
				t.Fatal(err)
			}
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				var req struct{ Messages []struct{ Content string } }
				if err := json.NewDecoder(r.Body).Decode(&req); err != nil || len(req.Messages) != 2 {
					t.Errorf("bad chat request: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				var user struct{ Request string }
				if err := json.Unmarshal([]byte(req.Messages[1].Content), &user); err != nil || user.Request != fixture.prompt {
					t.Errorf("wrong red-black tree request: %q (%v)", user.Request, err)
				}
				writeStoryboardCompletion(w, string(data))
			}))
			defer srv.Close()
			st, err := store.Open(":memory:")
			if err != nil {
				t.Fatal(err)
			}
			ctx, stop := context.WithTimeout(context.Background(), time.Minute)
			defer stop()
			visual := NewDeepSeekVisualService(st, ai.NewClient(srv.URL, "test-key", "test-model"))
			art, err := visual.Generate(ctx, fixture.prompt, VisualOptions{})
			if err != nil {
				t.Fatal(err)
			}
			look, ok := art.CurrentVersion()
			if !ok || look.Storyboard == nil || look.StepCount() != len(fixture.story.Frames) {
				t.Fatalf("lost red-black tree storyboard: %+v", look)
			}
			if exe := os.Getenv("NEROMANCER_TEST_MANIM"); exe != "" {
				renderer := NewManimService(t.TempDir(), exe)
				path, err := renderer.Render(ctx, art.Title, look)
				if err != nil {
					t.Fatal(err)
				}
				video, err := os.ReadFile(path)
				if err != nil || len(video) < 1024 || !bytes.Equal(video[4:8], []byte("ftyp")) {
					t.Fatalf("not an MP4: bytes=%d, error=%v", len(video), err)
				}
				if dir := os.Getenv("NEROMANCER_ANIMATION_AUDIT_DIR"); dir != "" {
					if err := os.MkdirAll(dir, 0o755); err != nil {
						t.Fatal(err)
					}
					out := filepath.Join(dir, fixture.name+".mp4")
					if err := os.WriteFile(out, video, 0o644); err != nil {
						t.Fatal(err)
					}
					t.Logf("rendered %s", out)
				}
			}
		})
	}
}

type treeStoryboard struct {
	name, prompt string
	story        domain.Storyboard
}

func redBlackStoryboards(t *testing.T) []treeStoryboard {
	t.Helper()
	beforeInsert := []treeMark{{10, 0, 56, 11, "ink"}, {5, 10, 34, 30, "rose"}}
	afterInsert := append(append([]treeMark{}, beforeInsert...), treeMark{3, 5, 17, 49, "rose"})
	insertRecolor := []treeMark{{10, 0, 56, 11, "rose"}, {5, 10, 34, 30, "ink"}, {3, 5, 17, 49, "rose"}}
	insertFixed := []treeMark{{5, 0, 50, 11, "ink"}, {3, 5, 25, 34, "rose"}, {10, 5, 75, 34, "rose"}}
	assertRedBlack(t, beforeInsert)
	assertRedBlack(t, insertFixed)

	beforeDelete := []treeMark{{10, 0, 48, 11, "ink"}, {5, 10, 23, 30, "ink"}, {15, 10, 70, 30, "ink"}, {18, 15, 86, 49, "rose"}}
	afterDelete := []treeMark{beforeDelete[0], beforeDelete[2], beforeDelete[3]}
	deleteRecolor := append([]treeMark{}, afterDelete...)
	deleteRecolor[2].color = "ink"
	deleteFixed := []treeMark{{15, 0, 50, 11, "ink"}, {10, 15, 25, 34, "ink"}, {18, 15, 75, 34, "ink"}}
	assertRedBlack(t, beforeDelete)
	assertRedBlack(t, deleteFixed)
	missingBlack := domain.StoryItem{ID: "nil", Kind: domain.StoryBox, Color: "gold", X: 23, Y: 30, W: 22, H: 10, Text: "缺一黑"}
	missingEdge := domain.StoryItem{ID: "to_nil", Kind: domain.StoryArrow, Color: "gold", X: 42, Y: 16, ToX: 29, ToY: 25}

	// Neutral colors here mark the rotation roles, not the red-black colors.
	beforeRotate := []treeMark{{20, 0, 43, 11, "blue"}, {10, 20, 20, 30, "blue"}, {30, 20, 70, 30, "teal"}, {25, 30, 55, 49, "gold"}, {40, 30, 85, 49, "blue"}}
	afterRotate := []treeMark{{30, 0, 57, 11, "teal"}, {20, 30, 33, 30, "blue"}, {40, 30, 83, 30, "blue"}, {10, 20, 17, 49, "blue"}, {25, 20, 51, 49, "gold"}}
	highlight := domain.StoryItem{ID: "beta_note", Kind: domain.StoryText, Color: "gold", X: 37, Y: 49, W: 16, H: 9, Text: "中间子树"}

	return []treeStoryboard{
		{"01-insert", "画红黑树插入：10 黑、5 红是它的左孩子。插入 3 后，展示重新染色和绕 10 右旋。", domain.Storyboard{
			Title: "红黑树 · 插入 3",
			Frames: []domain.StoryboardFrame{
				treeFrame("10 是黑根，5 是它的红色左孩子。", 1600, beforeInsert),
				treeFrame("3 以红色插到 5 的左边；两个红结点挨在一起了。", 2000, afterInsert),
				treeFrame("先把 5 染黑、10 染红，再准备绕 10 右旋。", 2200, insertRecolor),
				treeFrame("右旋后 5 成了黑根，3 和 10 都是红色孩子。", 2400, insertFixed),
			},
		}},
		{"02-delete", "画红黑树删除黑叶 5：10 黑根，兄弟 15 是黑色，远侄 18 是红色。展示为什么染色再左旋。", domain.Storyboard{
			Title: "红黑树 · 删除黑叶 5",
			Frames: []domain.StoryboardFrame{
				treeFrame("删前左右两边的黑高相等；没画出的空孩子都是黑色。", 1900, beforeDelete),
				treeFrame("删掉黑叶 5 后，10 的左边少了一个黑结点。", 2200, afterDelete, missingEdge, missingBlack),
				treeFrame("兄弟 15 是黑色，远侄 18 是红色。把 18 染黑，再绕 10 左旋。", 2500, deleteRecolor, missingEdge, missingBlack),
				treeFrame("15 成为黑根，10 和 18 都是黑色，左右黑高重新相等。", 2500, deleteFixed),
			},
		}},
		{"03-rotate", "画红黑树用到的左旋，只看指针。20 的右孩子是 30，30 的左子树是 25；旋转时别把 25 弄丢。", domain.Storyboard{
			Title: "树的左旋 · 接回中间子树",
			Frames: []domain.StoryboardFrame{
				treeFrame("这里用颜色分辨角色，只看结构。绕 20 左旋时，右孩子 30 上提。", 2400, beforeRotate),
				treeFrame("25 介于 20 和 30 之间，不能丢掉，也不能接到 20 左边。", 2400, beforeRotate, highlight),
				treeFrame("30 上提，20 接到它左边；25 接到 20 的右边。大小顺序不变。", 2600, afterRotate),
			},
		}},
	}
}

func treeFrame(caption string, hold int, nodes []treeMark, extras ...domain.StoryItem) domain.StoryboardFrame {
	byKey := make(map[int]treeMark, len(nodes))
	for _, node := range nodes {
		byKey[node.key] = node
	}
	frame := domain.StoryboardFrame{Caption: caption, HoldMS: hold}
	for _, node := range nodes {
		if node.parent == 0 {
			continue
		}
		parent := byKey[node.parent]
		dx, dy := float64(node.x-parent.x), float64(node.y-parent.y)
		length := math.Hypot(dx, dy)
		// Leave space at both ends of the arrow so it doesn't cover a node.
		rx, ry := int(math.Round(7*dx/length)), int(math.Round(7*dy/length))
		frame.Items = append(frame.Items, domain.StoryItem{
			ID: "to_" + strconv.Itoa(node.key), Kind: domain.StoryArrow, Color: "slate",
			X: parent.x + rx, Y: parent.y + ry, ToX: node.x - rx, ToY: node.y - ry,
		})
	}
	frame.Items = append(frame.Items, extras...)
	for _, node := range nodes {
		key := strconv.Itoa(node.key)
		frame.Items = append(frame.Items, domain.StoryItem{
			ID: "n_" + key, Kind: domain.StoryCircle, Color: node.color, X: node.x, Y: node.y, W: 12, H: 12, Text: key,
		})
	}
	return frame
}

// Check the stable trees before and after the demonstrated repair, not the
// deliberately broken intermediate frames. NIL contributes one black node.
func assertRedBlack(t *testing.T, nodes []treeMark) {
	t.Helper()
	children := make(map[int][]treeMark)
	for _, node := range nodes {
		children[node.parent] = append(children[node.parent], node)
	}
	if roots := children[0]; len(roots) != 1 || roots[0].color != "ink" {
		t.Fatal("expected one black root")
	}
	visited := make(map[int]bool)
	var walk func(treeMark, int, int) int
	walk = func(n treeMark, minKey, maxKey int) int {
		if visited[n.key] || n.key <= minKey || n.key >= maxKey || (n.color != "rose" && n.color != "ink") {
			t.Fatalf("invalid node %+v", n)
		}
		visited[n.key] = true
		left, right := 1, 1
		var hasLeft, hasRight bool
		for _, child := range children[n.key] {
			if n.color == "rose" && child.color == "rose" {
				t.Fatalf("red child %d of red parent %d", child.key, n.key)
			}
			if child.key < n.key && !hasLeft {
				hasLeft = true
				left = walk(child, minKey, n.key)
			} else if child.key > n.key && !hasRight {
				hasRight = true
				right = walk(child, n.key, maxKey)
			} else {
				t.Fatalf("not a binary search tree at %d", n.key)
			}
		}
		if left != right {
			t.Fatalf("black height differs at %d: left %d, right %d", n.key, left, right)
		}
		if n.color == "ink" {
			return left + 1
		}
		return left
	}
	walk(children[0][0], 0, 100)
	if len(visited) != len(nodes) {
		t.Fatal("expected every fixture node to be reachable")
	}
}
