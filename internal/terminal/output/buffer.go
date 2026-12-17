package output

import "strings"

// DefaultMaxEntries limits the number of retained
// output entries to control memory usage.
const DefaultMaxEntries = 1000

// Buffer stores the terminal's displayed output.
type Buffer struct {
	entries    []string
	maxEntries int
}

// NewBuffer creates an empty terminal output buffer.
func NewBuffer(maxEntries int) *Buffer {
	if maxEntries <= 0 {
		maxEntries = DefaultMaxEntries
	}

	return &Buffer{
		entries:    make([]string, 0),
		maxEntries: maxEntries,
	}
}

// Append adds an output entry to the buffer.
func (b *Buffer) Append(content string) {
	b.entries = append(b.entries, content)

	if excess := len(b.entries) - b.maxEntries; excess > 0 {
		copy(b.entries, b.entries[excess:])

		newLength := len(b.entries) - excess

		clear(b.entries[newLength:])

		b.entries = b.entries[:newLength]
	}
}

// Clear removes all displayed output.
func (b *Buffer) Clear() {
	clear(b.entries)

	b.entries = b.entries[:0]
}

// Content returns the complete terminal output.
func (b *Buffer) Content() string {
	return strings.Join(b.entries, "\n")
}

// Entries returns a copy of the stored output entries.
func (b *Buffer) Entries() []string {
	return append([]string(nil), b.entries...)
}

// Count returns the number of stored output entries.
func (b *Buffer) Count() int {
	return len(b.entries)
}

// IsEmpty reports whether the buffer contains no entries.
func (b *Buffer) IsEmpty() bool {
	return len(b.entries) == 0
}

// MaxEntries returns the configured entry limit.
func (b *Buffer) MaxEntries() int {
	return b.maxEntries
}
