package main

import (
	"math"
	"regexp"
	"sort"
	"strings"
)

var word = regexp.MustCompile(`[a-z0-9]{3,}`)

// Words that say nothing about an error.
var smallWords = regexp.MustCompile(`^(the|and|not|for|that|this|with|from|can|cannot|could|doesn|isn|use|uses|used|` +
	`because|has|been|you|your|are|com|example|error|errors|security|code|first|every|all)$`)

// strong is how much two entries of different languages must have in common.
const strong = 6

// addNear finds up to three other entries for the end of each page, for people who have a
// similar error. The best ones share words that few others have, like "sqlstate".
func addNear(entries []entry) {
	words := make([]map[string]bool, len(entries))
	count := map[string]int{} // how many entries have a word
	for i, e := range entries {
		words[i] = map[string]bool{}
		for _, w := range word.FindAllString(strings.ToLower(e.Title+" "+e.Example+" "+e.Path), -1) {
			if !words[i][w] && !smallWords.MatchString(w) {
				words[i][w] = true
				count[w]++
			}
		}
	}
	for i := range entries {
		score := make([]float64, len(entries))
		var others []int
		for j := range entries {
			if j == i {
				continue
			}
			// The order of a map is random, and adding the numbers in another order can change
			// the last digit. So the score is rounded, and the website is always the same.
			for w := range words[i] {
				if words[j][w] {
					score[j] += math.Log(float64(len(entries)) / float64(count[w]))
				}
			}
			score[j] = math.Round(score[j]*1000) / 1000
			same := language(entries[i]) == language(entries[j])
			if same {
				score[j] += 8
			}
			if same || score[j] >= strong {
				others = append(others, j)
			}
		}
		sort.SliceStable(others, func(a, b int) bool { return score[others[a]] > score[others[b]] })
		for _, j := range others[:min(3, len(others))] {
			e := entries[j]
			e.Near = nil
			entries[i].Near = append(entries[i].Near, e)
		}
	}
}
