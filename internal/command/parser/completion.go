package parser

import "unicode"

// CompletionToken tolerates unfinished quotes while editing. Only the part
// before the cursor is used to match, but the whole token is replaced.
func CompletionToken(line []rune, cursor int) (start, end int, prefix string) {
	var quote rune
	var value []rune
	for i, r := range line {
		if quote == 0 && unicode.IsSpace(r) {
			if i >= cursor {
				return start, i, string(value)
			}
			start = i + 1
			value = value[:0]
			continue
		}
		if quote == 0 && (r == '"' || r == '\'') {
			quote = r
			continue
		}
		if quote != 0 && r == quote {
			quote = 0
			continue
		}
		if i < cursor {
			value = append(value, r)
		}
	}
	return start, len(line), string(value)
}
