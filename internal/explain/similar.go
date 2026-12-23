package explain

import (
	"math"
	"regexp"
	"sort"
	"strings"

	"github.com/ultradevx/oopsdex/internal/handbook"
	"github.com/ultradevx/oopsdex/internal/logs"
)

// This file finds errors that look similar, for text that no pattern matches. It works
// like a search engine: a word that few entries have, like "circular", says more than one
// that many have. bot/search.js has a copy for the Discord bot and the website, and its
// test checks that both find the same.

const (
	maxSimilar = 3
	maxWords   = 60   // of one line
	maxLine    = 1000 // bytes: the start of a very long line is enough
	enough     = 0.45 // how much of the text must be in the entry, from 0 to 1
	shortText  = 5    // lines
)

// Text explains a text that somebody typed or pasted. Unlike in a log, all of it is about
// the error. So if the text is short, similar errors are found with a few words too, like
// "circular import".
func Text(text string, entries []handbook.Entry) (Report, error) {
	report, lines, err := read(strings.NewReader(text), entries)
	if err != nil || len(report.Findings) > 0 {
		return report, err
	}
	var all []string
	err = logs.EachLine(strings.NewReader(text), func(_ int, line []byte) {
		if s := strings.TrimSpace(string(line)); s != "" {
			all = append(all, s[:min(len(s), maxLine)])
		}
	})
	if len(all) <= shortText {
		lines = append(lines, strings.Join(all, " "))
	}
	report.Similar = similar(lines, entries)
	return report, err
}

// common words say nothing about an error, because they are everywhere.
var common = map[string]bool{}

func init() {
	for _, word := range strings.Fields("a an the of to in on is are was be by for with and or not it this that from at as has have " +
		"can cannot cant could no my your you after they its does doesn don t s if when " +
		"error errors exception fatal failed warning problem something nothing app code page") {
		common[word] = true
	}
}

var (
	camelCase  = regexp.MustCompile(`([a-z])([A-Z])`)
	partOfWord = regexp.MustCompile(`[a-z0-9]+`)
	wholeWord  = regexp.MustCompile(`[a-z0-9_.]*[a-z0-9]`)
	escaped    = regexp.MustCompile(`\\.`) // like \d in a pattern
)

// wordsOf returns the words of a text, each one once: "java.lang.NullPointerException" is
// one word, and also gives java, lang, null and pointer.
func wordsOf(text string) []string {
	all := partOfWord.FindAllString(strings.ToLower(camelCase.ReplaceAllString(text, "$1 $2")), -1)
	all = append(all, wholeWord.FindAllString(strings.ToLower(text), -1)...)
	var words []string
	seen := map[string]bool{}
	for _, word := range all {
		if len(word) < 2 || common[word] {
			continue
		}
		if len(word) > 4 {
			for _, end := range []string{"ing", "ed", "es", "s"} {
				if short, ok := strings.CutSuffix(word, end); ok {
					word = short
					break
				}
			}
		}
		if !seen[word] {
			seen[word] = true
			words = append(words, word)
		}
	}
	return words
}

// sameWithTypo says whether only one letter is wrong, missing, extra or swapped.
func sameWithTypo(a, b string) bool {
	if min(len(a), len(b)) < 5 || len(a)-len(b) > 1 || len(b)-len(a) > 1 {
		return false
	}
	for a != "" && b != "" && a[0] == b[0] {
		a, b = a[1:], b[1:]
	}
	if a == "" || b == "" {
		return true // the last letter is missing or extra
	}
	return a[1:] == b || a == b[1:] || a[1:] == b[1:] ||
		len(a) > 1 && len(b) > 1 && a[0] == b[1] && a[1] == b[0] && a[2:] == b[2:]
}

// similar returns up to three entries that have the words of a line, the best one first.
func similar(lines []string, entries []handbook.Entry) []*handbook.Entry {
	if len(lines) == 0 {
		return nil
	}
	// Where a word is in an entry says how much it counts.
	weights := make([]map[string]float64, len(entries))
	count := map[string]int{} // how many entries have a word
	var known []string        // the same words, always in the same order
	for i, e := range entries {
		weights[i] = map[string]float64{}
		add := func(weight float64, texts ...string) {
			for _, word := range wordsOf(strings.Join(texts, " ")) {
				if weights[i][word] == 0 {
					if count[word] == 0 {
						known = append(known, word)
					}
					count[word]++
				}
				weights[i][word] = max(weights[i][word], weight)
			}
		}
		for _, p := range e.Patterns {
			add(1, escaped.ReplaceAllString(p.String(), " "))
		}
		add(0.9, e.Examples...)
		add(0.8, e.Title, strings.NewReplacer("/", " ", "-", " ").Replace(e.ID))
		add(0.35, e.Cause, e.Fix)
	}
	rare := func(word string) float64 {
		n := float64(count[word])
		if n == 0 {
			n = 0.6
		}
		return math.Log(1 + float64(len(entries))/n)
	}

	best := make([]float64, len(entries))
	for _, line := range lines {
		words := wordsOf(line)
		words = words[:min(len(words), maxWords)]
		sure := make([]float64, len(words))
		total := 0.0
		for i, word := range words {
			sure[i] = 1
			if count[word] == 0 {
				sure[i] = 0.8
				for _, other := range known {
					if sameWithTypo(word, other) {
						words[i] = other
						break
					}
				}
			}
			total += rare(words[i])
		}
		for e := range entries {
			score := 0.0
			for i, word := range words {
				score += weights[e][word] * sure[i] * rare(word)
			}
			if total > 0 {
				best[e] = max(best[e], score/total)
			}
		}
	}

	var found []int
	for e, score := range best {
		if score >= enough {
			found = append(found, e)
		}
	}
	sort.SliceStable(found, func(i, j int) bool { return best[found[i]] > best[found[j]] })
	var out []*handbook.Entry
	for _, e := range found[:min(len(found), maxSimilar)] {
		if best[e] > best[found[0]]*0.6 {
			out = append(out, &entries[e])
		}
	}
	return out
}
