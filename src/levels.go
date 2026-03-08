package main

import (
	"fmt"
	"os"
	"strings"
)

// Level defines a typing lesson with specific keys to practice.
type Level struct {
	Name    string   // Human-readable name
	NewKeys []rune   // Keys introduced at this level
	Drills  []string // Fixed drill patterns (used when real words are scarce)
}

// levels defines the progressive key introduction order.
// Each level adds new keys while all previous keys remain available.
var levels = []Level{
	{
		Name:    "Home anchors (f j)",
		NewKeys: []rune{'f', 'j'},
		Drills:  []string{"ff", "jj", "fj", "jf", "fjf", "jfj", "ffj", "jjf", "fjfj", "jfjf"},
	},
	{
		Name:    "Home row expand (d k)",
		NewKeys: []rune{'d', 'k'},
		Drills:  []string{"dd", "kk", "dk", "kd", "fdk", "jkd", "dkf", "kjf", "dfk", "kfj", "dfjk", "kjfd"},
	},
	{
		Name:    "Home row expand (s l)",
		NewKeys: []rune{'s', 'l'},
		Drills:  []string{"ss", "ll", "sl", "ls", "sdf", "lkj", "sldk", "lskf", "flds", "jskl", "flask", "salads"},
	},
	{
		Name:    "Full home row (a ;)",
		NewKeys: []rune{'a', ';'},
		Drills:  []string{"aa", "asd", "ads", "ask", "lad", "lads", "dads", "fad", "fads", "flask", "salad", "fall", "falls", "slacks", "lass"},
	},
	{
		Name:    "Home row center (g h)",
		NewKeys: []rune{'g', 'h'},
		Drills:  []string{"gag", "hag", "gash", "hash", "shag", "glad", "half", "flash", "lash", "dash", "ghash", "shall"},
	},
	{
		Name:    "Top row middle (e i)",
		NewKeys: []rune{'e', 'i'},
		Drills:  []string{"die", "did", "fie", "hid", "side", "hide", "like", "file", "life", "kids", "idea", "skill", "field", "shield"},
	},
	{
		Name:    "Top row index (r u)",
		NewKeys: []rune{'r', 'u'},
		Drills:  []string{"red", "fur", "rug", "ride", "rule", "rush", "dire", "used", "sure", "large", "argued", "figure", "league"},
	},
	{
		Name:    "Top row ring (w o)",
		NewKeys: []rune{'w', 'o'},
		Drills:  []string{"who", "low", "how", "row", "wood", "word", "work", "show", "would", "world", "follow", "whole", "forward"},
	},
	{
		Name:    "Top row pinky (q p)",
		NewKeys: []rune{'q', 'p'},
		Drills:  []string{"pop", "pig", "peg", "page", "push", "pulled", "pered", "keep", "people", "Europe", "equipped"},
	},
	{
		Name:    "Top row reach (t y)",
		NewKeys: []rune{'t', 'y'},
		Drills:  []string{"yet", "the", "try", "your", "they", "type", "year", "their", "right", "still", "study", "thirty", "pretty", "system"},
	},
	{
		Name:    "Bottom row middle (c ,)",
		NewKeys: []rune{'c', ','},
		Drills:  []string{"cut", "act", "city", "could", "court", "school", "picture", "process", "society", "practice"},
	},
	{
		Name:    "Bottom row index (v m)",
		NewKeys: []rune{'v', 'm'},
		Drills:  []string{"vim", "move", "much", "very", "movie", "music", "might", "every", "improve", "provide", "discover"},
	},
	{
		Name:    "Bottom row ring (x .)",
		NewKeys: []rune{'x', '.'},
		Drills:  []string{"fix", "mix", "six", "text", "extra", "exist", "excite", "complex", "example", "explore", "express"},
	},
	{
		Name:    "Bottom row pinky (z /)",
		NewKeys: []rune{'z', '/'},
		Drills:  []string{"zip", "zoo", "quiz", "size", "prize", "fuzzy", "fizz", "froze", "puzzle", "organize"},
	},
	{
		Name:    "Bottom row reach (b n)",
		NewKeys: []rune{'b', 'n'},
		Drills:  []string{"not", "been", "begin", "born", "bring", "brown", "number", "being", "between", "behind", "benefit"},
	},
	{
		Name:    "Full keyboard",
		NewKeys: []rune{},
		Drills:  nil, // Uses real words only
	},
}

// unlockedKeys returns all keys available up to and including the given level.
func unlockedKeys(level int) map[rune]bool {
	keys := map[rune]bool{}
	for i := 0; i <= level && i < len(levels); i++ {
		for _, k := range levels[i].NewKeys {
			keys[k] = true
		}
	}
	return keys
}

// wordFitsKeys returns true if every character in the word is in the allowed key set.
func wordFitsKeys(word string, keys map[rune]bool) bool {
	for _, c := range word {
		if !keys[c] {
			return false
		}
	}
	return len(word) > 0
}

// filterWords returns words from the list that only use the given keys.
func filterWords(words []string, keys map[rune]bool) []string {
	var result []string
	for _, w := range words {
		if wordFitsKeys(w, keys) {
			result = append(result, w)
		}
	}
	return result
}

// generateLevelText creates practice text for a given level.
// It mixes drill patterns with real words that fit the unlocked keys.
func generateLevelText(n int, level int, allWords []string) string {
	if level < 0 || level >= len(levels) {
		level = len(levels) - 1
	}

	keys := unlockedKeys(level)
	realWords := filterWords(allWords, keys)
	drills := levels[level].Drills

	// Collect drills from current and previous levels
	var allDrills []string
	for i := 0; i <= level && i < len(levels); i++ {
		allDrills = append(allDrills, levels[i].Drills...)
	}

	// Filter drills to only those that fit unlocked keys
	var validDrills []string
	for _, d := range allDrills {
		if wordFitsKeys(d, keys) {
			validDrills = append(validDrills, d)
		}
	}

	// Decide mix ratio: more real words as levels progress
	// Early levels: mostly drills. Later levels: mostly real words.
	var pool []string
	if len(realWords) >= 20 {
		// Enough real words: 70% real, 30% drills
		for i := 0; i < 7; i++ {
			pool = append(pool, realWords...)
		}
		for i := 0; i < 3; i++ {
			pool = append(pool, validDrills...)
		}
	} else if len(realWords) >= 5 {
		// Some real words: 40% real, 60% drills
		for i := 0; i < 4; i++ {
			pool = append(pool, realWords...)
		}
		for i := 0; i < 6; i++ {
			pool = append(pool, validDrills...)
		}
	} else {
		// Few real words: drills + any available real words
		pool = append(pool, validDrills...)
		for i := 0; i < 3; i++ {
			pool = append(pool, realWords...)
		}
	}

	// Last level: only real words, no drills
	if level == len(levels)-1 && drills == nil {
		pool = realWords
		if len(pool) == 0 {
			pool = allWords
		}
	}

	if len(pool) == 0 {
		pool = validDrills
	}
	if len(pool) == 0 {
		pool = []string{"fff", "jjj", "fjf", "jfj"}
	}

	return randomText(n, pool)
}

// generateLevelTest returns a test function for the given level.
func generateLevelTest(level int, n int, g int) func() []segment {
	var b []byte
	if b = readResource("words", "1000en"); b == nil {
		die("Could not load word list for level mode.")
	}

	allWords := strings.Fields(string(b))

	return func() []segment {
		segments := make([]segment, g)
		for i := 0; i < g; i++ {
			segments[i] = segment{generateLevelText(n, level, allWords), ""}
		}
		return segments
	}
}

// levelName returns a display string for the level.
func levelName(level int) string {
	if level < 0 || level >= len(levels) {
		return "Unknown"
	}
	return levels[level].Name
}

// levelRange returns the total number of levels.
func levelRange() int {
	return len(levels)
}

// printLevels prints all available levels to stdout.
func printLevels() {
	for i, l := range levels {
		var keyList []string
		for _, k := range l.NewKeys {
			keyList = append(keyList, string(k))
		}

		newKeysStr := strings.Join(keyList, " ")
		if len(keyList) == 0 {
			newKeysStr = "all"
		}

		Printf("  Level %-2d  %-30s  New keys: %s\n", i+1, l.Name, newKeysStr)
	}
}

// Printf is a helper that prints to stdout.
func Printf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stdout, format, args...)
}
