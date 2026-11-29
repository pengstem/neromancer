package service

import (
	"testing"

	"github.com/pengstem/neromancer/internal/store"
)

func TestSeedGlobeLabelEachHasMatchingRecord(t *testing.T) {
	st, err := store.Open(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	if err := st.SeedIfEmpty(); err != nil {
		t.Fatal(err)
	}
	org := NewOrganizeService(st)
	nodes, counts, _, _, err := org.ListVault()
	if err != nil {
		t.Fatal(err)
	}
	digest := org.BuildDashboardDigest(nodes, counts, nil)
	if len(digest.WordCloud) == 0 {
		t.Fatal("expected seeded globe labels")
	}

	byTag := make(map[string]int)
	for _, n := range nodes {
		seen := map[string]struct{}{}
		for _, tag := range n.Tags {
			if _, ok := seen[tag]; ok {
				continue
			}
			seen[tag] = struct{}{}
			byTag[tag]++
		}
	}

	for _, term := range digest.WordCloud {
		if term.Kind != "tag" || term.FilterTag != term.Word {
			t.Fatalf("globe label %q is not a tag (kind=%s filter=%q)", term.Word, term.Kind, term.FilterTag)
		}
		if byTag[term.Word] == 0 {
			t.Fatalf("globe label %q has no matching record", term.Word)
		}
		found := false
		for _, n := range nodes {
			if n.ID != term.TopNodeID {
				continue
			}
			for _, tag := range n.Tags {
				if tag == term.Word {
					found = true
				}
			}
		}
		if !found {
			t.Fatalf("globe label %q top node %s does not carry that tag", term.Word, term.TopNodeID)
		}
	}

	solo := []string{"晨间仪式", "珊瑚花瓣", "郁金香", "钴蓝玻璃", "语音记忆球"}
	for _, tag := range solo {
		if byTag[tag] != 1 {
			t.Fatalf("tag %q should belong to exactly one record, got %d", tag, byTag[tag])
		}
	}
}
