package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"github.com/pengstem/neromancer/internal/domain"
)

const diagramPrompt = `把用户的描述整理成一张可编辑的结构图。适合画流程、算法结构、关系、对比。如果需求很大，就选出主干，不要把段落塞进框里。标题和标签跟用户用同一种语言，短、准确、有用。
只输出一个 json 对象，只有 title、nodes、edges 三个字段。不写代码、链接或其他字段。
nodes 有 1 到 18 项。每项填写 id（小写字母开头，最多20位小写字母、数字或下划线）、label（最多24字，尽量不超过10字）、shape（box、ellipse、diamond）、color（ink、blue、teal、gold、rose、slate）、col（整数0到5，越大越靠右）、row（整数0到7，越大越靠下）。id 和格子都不能重复。标题最多36字。
edges 有 0 到 28 项，每项 from、to 必须是不同的节点 id，label 可选（最多14字）。同一个方向的边不能重复。流程尽量从上到下；树的分支左右分开；并排列出对比项时不必硬加箭头。用相邻格子，不留无意义的空行列。
示例 json：
{"title":"BFS 怎么走","nodes":[{"id":"start","label":"起点入队","shape":"ellipse","color":"teal","col":0,"row":0},{"id":"pop","label":"取出队首","shape":"box","color":"blue","col":0,"row":1},{"id":"next","label":"还有没访问的邻居？","shape":"diamond","color":"gold","col":0,"row":2},{"id":"add","label":"标记并入队","shape":"box","color":"blue","col":1,"row":2}],"edges":[{"from":"start","to":"pop"},{"from":"pop","to":"next"},{"from":"next","to":"add","label":"有"}]}`

var ErrDiagramInvalid = errors.New("这次没画出可用的草图，试试只描述一个结构")

func (c *Client) ComposeDiagram(ctx context.Context, prompt string) (domain.Diagram, error) {
	prompt = strings.TrimSpace(prompt)
	if prompt == "" {
		return domain.Diagram{}, errors.New("先说一句想画什么")
	}
	if utf8.RuneCountInString(prompt) > 1200 {
		return domain.Diagram{}, errors.New("这段描述有点长，先缩到 1200 字以内")
	}
	payload, err := json.Marshal(struct {
		Request string `json:"request"`
	}{Request: prompt})
	if err != nil {
		return domain.Diagram{}, err
	}
	drawing, err := c.requestDiagram(ctx, diagramPrompt, string(payload))
	if ctx.Err() == nil && (errors.Is(err, ErrDiagramInvalid) || errors.Is(err, errChatOutputTruncated) || errors.Is(err, errChatEmptyContent)) {
		return c.requestDiagram(ctx, diagramPrompt+"\n这次最多用7个节点。检查每条箭头的两端确实存在，再返回完整 json。", string(payload))
	}
	return drawing, err
}

func (c *Client) requestDiagram(ctx context.Context, system, user string) (domain.Diagram, error) {
	raw, err := c.chatWithOptions(ctx, system, user, chatOptions{
		format: "json_object", maxTokens: 6144, shorterReasoning: true,
	})
	if err != nil {
		return domain.Diagram{}, err
	}
	if len(raw) > 16*1024 {
		return domain.Diagram{}, ErrDiagramInvalid
	}
	var d domain.Diagram
	decoder := json.NewDecoder(strings.NewReader(trimJSONFence(raw)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&d); err != nil {
		return domain.Diagram{}, fmt.Errorf("%w: %v", ErrDiagramInvalid, err)
	}
	if err := decoder.Decode(new(json.RawMessage)); err != io.EOF {
		return domain.Diagram{}, ErrDiagramInvalid
	}
	if err := d.Validate(); err != nil {
		return domain.Diagram{}, fmt.Errorf("%w: %v", ErrDiagramInvalid, err)
	}
	return d, nil
}
