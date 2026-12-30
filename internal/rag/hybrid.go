package rag

import (
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	// minSimilarity drops vector hits below this cosine similarity so weak
	// matches do not end up in the LLM context.
	minSimilarity = 0.35
	// rrfK is the standard Reciprocal Rank Fusion damping constant.
	rrfK = 60.0
	// snippetRunes bounds the per-document text handed to the LLM.
	snippetRunes = 1200
	// minTermRunes ignores very short query words when locating a match.
	minTermRunes = 3
)

// hit is a search result from either the vector index or keyword search.
type hit struct {
	ID         int
	Title      string
	Content    string
	Created    string
	Similarity float32 // 0 for keyword-only hits
}

// filterBySimilarity keeps vector hits with similarity >= min.
func filterBySimilarity(hits []hit, min float32) []hit {
	out := make([]hit, 0, len(hits))
	for _, h := range hits {
		if h.Similarity >= min {
			out = append(out, h)
		}
	}
	return out
}

// fuseRRF merges ranked lists with Reciprocal Rank Fusion, de-duplicates by
// document ID and returns at most limit hits. A vector hit's similarity is
// preserved when the same document also appears in the keyword list.
func fuseRRF(limit int, lists ...[]hit) []hit {
	type entry struct {
		h     hit
		score float64
		first int // tie-breaker: order of first appearance
	}
	entries := map[int]*entry{}
	order := 0
	for _, list := range lists {
		for rank, h := range list {
			e, ok := entries[h.ID]
			if !ok {
				e = &entry{h: h, first: order}
				entries[h.ID] = e
				order++
			}
			e.score += 1.0 / (rrfK + float64(rank+1))
			if h.Similarity > e.h.Similarity {
				e.h.Similarity = h.Similarity
			}
			if e.h.Created == "" {
				e.h.Created = h.Created
			}
		}
	}
	all := make([]*entry, 0, len(entries))
	for _, e := range entries {
		all = append(all, e)
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].score != all[j].score {
			return all[i].score > all[j].score
		}
		return all[i].first < all[j].first
	})
	if limit > 0 && len(all) > limit {
		all = all[:limit]
	}
	out := make([]hit, len(all))
	for i, e := range all {
		out[i] = e.h
	}
	return out
}

// sortByCreatedDesc orders hits newest first; hits without a date go last.
// ISO dates sort correctly as strings.
func sortByCreatedDesc(hits []hit) {
	sort.SliceStable(hits, func(i, j int) bool {
		ci, cj := hits[i].Created, hits[j].Created
		if cj == "" {
			return ci != ""
		}
		if ci == "" {
			return false
		}
		return ci > cj
	})
}

// buildSnippet returns the start of content (metadata header + beginning) and,
// if a query term occurs beyond it, a window around the first such match.
func buildSnippet(content, query string, maxRunes int) string {
	if utf8.RuneCountInString(content) <= maxRunes {
		return content
	}
	runes := []rune(content)
	headLen := maxRunes / 2
	head := string(runes[:headLen])

	lower := []rune(strings.ToLower(content))
	if len(lower) != len(runes) { // case folding changed rune count; skip match window
		return head + "…"
	}
	matchAt := -1
	for _, term := range strings.Fields(strings.ToLower(query)) {
		if utf8.RuneCountInString(term) < minTermRunes {
			continue
		}
		if idx := indexRunes(lower[headLen:], []rune(term)); idx >= 0 {
			if pos := headLen + idx; matchAt < 0 || pos < matchAt {
				matchAt = pos
			}
		}
	}
	if matchAt < 0 {
		return string(runes[:maxRunes]) + "…"
	}
	winLen := maxRunes - headLen
	start := matchAt - winLen/2
	if start < headLen {
		start = headLen
	}
	end := start + winLen
	if end > len(runes) {
		end = len(runes)
	}
	return head + "…\n…" + string(runes[start:end]) + "…"
}

// indexRunes returns the index of the first occurrence of sub in s, or -1.
func indexRunes(s, sub []rune) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		match := true
		for j := range sub {
			if s[i+j] != sub[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
