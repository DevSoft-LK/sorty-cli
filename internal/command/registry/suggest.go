package registry

import "sort"

// Suggest returns only the closest spellings, grouping aliases of one command.
func (r *Registry) Suggest(word string) []string {
	word = normalize(word)
	if len(word) < 2 || len(word) > 64 || r.Exists(word) {
		return nil
	}
	best := 1
	if len(word) >= 6 {
		best = 2
	}
	var matches []string
	for _, def := range r.List() {
		choice := ""
		score := best + 1
		for _, name := range append([]string{def.Name}, def.Aliases...) {
			if len(name) < 2 || len(name) > len(word)+best || len(word) > len(name)+best {
				continue
			}
			// Two-letter inputs are noisy. Only suggest an exact swap.
			if len(word) == 2 && (len(name) != 2 || word[0] != name[1] || word[1] != name[0]) {
				continue
			}
			if dist := editDistance(word, name); dist < score {
				choice, score = name, dist
			}
		}
		if score > best {
			continue
		}
		if score < best {
			matches = nil
			best = score
		}
		matches = append(matches, choice)
	}
	sort.Strings(matches)
	return matches
}

// Registered names are ASCII. Adjacent swaps count as one edit.
func editDistance(a, b string) int {
	rows := make([][]int, len(a)+1)
	for i := range rows {
		rows[i] = make([]int, len(b)+1)
		rows[i][0] = i
	}
	for j := range rows[0] {
		rows[0][j] = j
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			rows[i][j] = min(rows[i-1][j]+1, rows[i][j-1]+1, rows[i-1][j-1]+cost)
			if i > 1 && j > 1 && a[i-1] == b[j-2] && a[i-2] == b[j-1] {
				rows[i][j] = min(rows[i][j], rows[i-2][j-2]+1)
			}
		}
	}
	return rows[len(a)][len(b)]
}
