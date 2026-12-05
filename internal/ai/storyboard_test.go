package ai

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestComposeStoryboardUsesConfiguredJSONChatAndRetriesTruncation(t *testing.T) {
	valid, err := os.ReadFile("../testdata/storyboard.json")
	if err != nil {
		t.Fatal(err)
	}
	client := NewClient("https://api.example.com/v1/", "test-key", "my-deepseek-model")
	calls := 0
	client.http.Transport = chatTestTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-key" || req.Model != "my-deepseek-model" || req.ResponseFormat["type"] != "json_object" || req.MaxTokens != 8192 || req.ReasoningEffort != "" {
			t.Fatalf("wrong storyboard request: %s %s %+v", r.Method, r.URL, req)
		}
		prompt, _ := req.Messages[0].Content.(string)
		if !strings.Contains(prompt, `"frames"`) || !strings.Contains(prompt, "json") || req.Messages[1].Content != `{"request":"比较并交换 3 和 1"}` {
			t.Fatalf("wrong storyboard messages: %+v", req.Messages)
		}
		if calls == 1 {
			return storyboardTestResponse("length", `{"title":`), nil
		}
		if !strings.Contains(prompt, "这次用2到4步") {
			t.Fatal("retry did not ask for a shorter storyboard")
		}
		return storyboardTestResponse("stop", "```JSON\n"+string(valid)+"\n```"), nil
	})
	board, err := client.ComposeStoryboard(context.Background(), "比较并交换 3 和 1", nil)
	if err != nil || len(board.Frames) != 3 || calls != 2 {
		t.Fatalf("board=%+v, err=%v, HTTP calls=%d", board, err, calls)
	}
}

func TestComposeStoryboardHandlesBlankJSONOnOfficialDeepSeek(t *testing.T) {
	valid, err := os.ReadFile("../testdata/storyboard.json")
	if err != nil {
		t.Fatal(err)
	}
	client := NewClient("https://api.deepseek.com/v1", "test-key", "deepseek-flash")
	calls := 0
	client.http.Transport = chatTestTransport(func(r *http.Request) (*http.Response, error) {
		calls++
		var req chatRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.ReasoningEffort != "low" || req.MaxTokens != 8192 {
			t.Fatalf("storyboard needs room for JSON, got effort %q, limit %d", req.ReasoningEffort, req.MaxTokens)
		}
		if calls == 1 {
			return storyboardTestResponse("stop", "  "), nil
		}
		return storyboardTestResponse("stop", string(valid)), nil
	})
	if _, err := client.ComposeStoryboard(context.Background(), "画个球", nil); err != nil || calls != 2 {
		t.Fatalf("blank JSON should get one retry: calls=%d, err=%v", calls, err)
	}
}

func TestComposeStoryboardRejectsExtraAndUnsafeOutput(t *testing.T) {
	valid, err := os.ReadFile("../testdata/storyboard.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, reply string }{
		{"empty object", `{}`},
		{"unknown field", `{"script":"print(1)",` + string(valid[1:])},
		{"unexpected object kind", strings.Replace(string(valid), `"kind":"circle"`, `"kind":"python"`, 1)},
		{"trailing payload", string(valid) + ` {"title":"额外内容"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			client := NewClient("https://api.example.com", "test-key", "deepseek-chat")
			calls := 0
			client.http.Transport = chatTestTransport(func(*http.Request) (*http.Response, error) {
				calls++
				return storyboardTestResponse("stop", tc.reply), nil
			})
			board, err := client.ComposeStoryboard(context.Background(), "画个球", nil)
			if !errors.Is(err, ErrStoryboardInvalid) || len(board.Frames) != 0 || calls != 2 {
				t.Fatalf("board=%+v, err=%v, calls=%d", board, err, calls)
			}
		})
	}
}

func storyboardTestResponse(reason, content string) *http.Response {
	w := httptest.NewRecorder()
	_ = json.NewEncoder(w).Encode(map[string]any{"choices": []any{map[string]any{
		"finish_reason": reason,
		"message":       map[string]string{"content": content},
	}}})
	return w.Result()
}
