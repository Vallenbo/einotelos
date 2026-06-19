package main

import "sort"

// rrfMerge 使用 Reciprocal Rank Fusion 融合两路检索结果。
// k 是平滑参数（通常 60），值越小排名靠前的文档权重越高。
func rrfMerge(dense, sparse []ScoredDoc, k int) []ScoredDoc {
	scores := make(map[string]float64)
	docMap := make(map[string]Doc)

	for _, d := range dense {
		scores[d.ID] += 1.0 / (float64(k) + float64(d.Rank))
		docMap[d.ID] = d.Doc
	}
	for _, d := range sparse {
		scores[d.ID] += 1.0 / (float64(k) + float64(d.Rank))
		docMap[d.ID] = d.Doc
	}

	var merged []ScoredDoc
	for id, score := range scores {
		merged = append(merged, ScoredDoc{Doc: docMap[id], Score: score})
	}
	sort.Slice(merged, func(i, j int) bool {
		return merged[i].Score > merged[j].Score
	})
	return merged
}

// weightedSumMerge 对两路分数分别归一化后加权求和。
func weightedSumMerge(dense, sparse []ScoredDoc, wDense, wSparse float64) []ScoredDoc {
	normalize := func(items []ScoredDoc) {
		if len(items) == 0 {
			return
		}
		maxVal := items[0].Score
		minVal := items[len(items)-1].Score
		rangeVal := maxVal - minVal
		if rangeVal == 0 {
			rangeVal = 1
		}
		for i := range items {
			items[i].Score = (items[i].Score - minVal) / rangeVal
		}
	}

	normalize(dense)
	normalize(sparse)

	scores := make(map[string]float64)
	docMap := make(map[string]Doc)

	for _, d := range dense {
		scores[d.ID] += d.Score * wDense
		docMap[d.ID] = d.Doc
	}
	for _, d := range sparse {
		scores[d.ID] += d.Score * wSparse
		docMap[d.ID] = d.Doc
	}

	var merged []ScoredDoc
	for id, score := range scores {
		merged = append(merged, ScoredDoc{Doc: docMap[id], Score: score})
	}
	sort.Slice(merged, func(i, j int) bool {
		return merged[i].Score > merged[j].Score
	})
	return merged
}
