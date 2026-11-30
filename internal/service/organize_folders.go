package service

import (
	"context"
	"strings"

	"github.com/pengstem/neromancer/internal/ai"
	"github.com/pengstem/neromancer/internal/domain"
)

// ListAllEvidences exposes the vault's raw evidences.
func (s *OrganizeService) ListAllEvidences() ([]domain.RawEvidence, error) {
	return s.store.ListAllEvidences()
}

// ReorganizeFoldersWithAI asks DeepSeek to re-cluster every idea into topics and refine cross-links.
func (s *OrganizeService) ReorganizeFoldersWithAI(ctx context.Context, aiClient *ai.Client) error {
	if aiClient == nil || !aiClient.Configured() {
		return ai.ErrMissingAPIKey
	}
	nodes, err := s.store.ListNodes()
	if err != nil || len(nodes) == 0 {
		return err
	}
	digests := make([]ai.NodeDigest, 0, len(nodes))
	byID := make(map[string]domain.IdeaNode, len(nodes))
	for _, n := range nodes {
		byID[n.ID] = n
		digests = append(digests, ai.NodeDigest{
			ID:      n.ID,
			Folder:  domain.ResolveIdeaFolder(n),
			Title:   n.Title,
			Summary: n.ConversationalSummary,
			Tags:    n.Tags,
		})
	}
	assignments, err := aiClient.SummarizeVaultFolders(ctx, digests)
	if err != nil {
		return err
	}
	for _, asg := range assignments {
		n, ok := byID[asg.NodeID]
		if !ok {
			continue
		}
		if f := strings.TrimSpace(asg.Folder); f != "" {
			n.Folder = f
		}
		if asg.RelatedIDs != nil {
			n.RelatedIDs = filterValidOtherIDs(n.ID, asg.RelatedIDs, byID)
		}
		if err := s.store.UpsertNode(n); err != nil {
			return err
		}
		byID[n.ID] = n
	}
	return nil
}

var broadUmbrellaTags = map[string]bool{
	"随口一记": true, "语音闪念": true, "图像灵感": true, "手绘草图": true,
	"生活美学": true, "学习笔记": true, "日常记录": true, "工作思考": true,
	"奇思妙想": true, "阅读摘录": true, "随手闪念": true, "多端协同": true,
}

// notesNaturallyRelated returns true ONLY when two IdeaNodes share a specific, concrete
// domain tag or concrete concept phrase — never linking notes merely for sharing a folder or broad category!
func notesNaturallyRelated(a, b domain.IdeaNode) bool {
	tagSet := make(map[string]bool, len(a.Tags))
	for _, t := range a.Tags {
		clean := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(t), "#＃"))
		if clean != "" && !broadUmbrellaTags[clean] {
			tagSet[clean] = true
		}
	}
	for _, t := range b.Tags {
		clean := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(t), "#＃"))
		if tagSet[clean] {
			return true
		}
	}

	// Concrete curated phrase overlap (e.g. both discuss "郁金香", "钴蓝玻璃", "转移概率", "蒙特卡洛", "手表盲操")
	hayA := a.Title + " " + a.ConversationalSummary
	hayB := b.Title + " " + b.ConversationalSummary
	for _, phrase := range curatedConceptPhrases {
		if strings.Contains(hayA, phrase) && strings.Contains(hayB, phrase) {
			return true
		}
	}

	// Specific >=3-rune title token overlap (e.g. "郁金香", "强化学习", "着色器", "花瓶")
	toksA := specificTitleKeywords(a.Title)
	toksB := specificTitleKeywords(b.Title)
	for tok := range toksA {
		if toksB[tok] {
			return true
		}
	}
	return false
}

var genericTitleWords = map[string]bool{
	"用一个": true, "做一颗": true, "做温暖": true, "到底差": true, "哪一步": true,
	"有模型": true, "免模型": true, "不完美": true, "一株": true, "一个": true,
}

func specificTitleKeywords(title string) map[string]bool {
	out := make(map[string]bool)
	for _, kw := range []string{
		"郁金香", "花瓶", "钴蓝", "花盆", "薄荷", "虹吸", "焦散",
		"着色器", "噪点", "法线", "渲染管线",
		"强化学习", "马尔可夫", "转移概率", "动态规划", "蒙特卡洛",
		"手表", "盲操", "语音球", "语音记忆球",
	} {
		if strings.Contains(title, kw) && !genericTitleWords[kw] {
			out[kw] = true
		}
	}
	return out
}

func filterValidOtherIDs(selfID string, ids []string, valid map[string]domain.IdeaNode) []string {
	var out []string
	seen := make(map[string]bool)
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || id == selfID || seen[id] {
			continue
		}
		if _, ok := valid[id]; ok {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
