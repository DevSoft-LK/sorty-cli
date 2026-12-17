package output

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewBuffer(t *testing.T) {
	buffer := NewBuffer(10)

	require.True(t, buffer.IsEmpty())
	require.Zero(t, buffer.Count())
	require.Empty(t, buffer.Content())
	require.Empty(t, buffer.Entries())
	require.Equal(t, 10, buffer.MaxEntries())
}

func TestNewBufferDefaultLimit(t *testing.T) {
	for _, limit := range []int{0, -1, -100} {
		buffer := NewBuffer(limit)

		require.Equal(t, DefaultMaxEntries, buffer.MaxEntries())
	}
}

func TestBufferAppend(t *testing.T) {
	buffer := NewBuffer(10)

	buffer.Append("Hello Sorty")

	require.False(t, buffer.IsEmpty())
	require.Equal(t, 1, buffer.Count())
	require.Equal(t, "Hello Sorty", buffer.Content())
}

func TestBufferMultipleEntries(t *testing.T) {
	buffer := NewBuffer(10)

	buffer.Append("First")
	buffer.Append("Second")
	buffer.Append("Third")

	require.Equal(t, 3, buffer.Count())

	require.Equal(
		t,
		"First\nSecond\nThird",
		buffer.Content(),
	)

	require.Equal(
		t,
		[]string{"First", "Second", "Third"},
		buffer.Entries(),
	)
}

func TestBufferMultilineContent(t *testing.T) {
	buffer := NewBuffer(10)

	buffer.Append("Line one\nLine two")
	buffer.Append("Line three")

	require.Equal(t, 2, buffer.Count())

	require.Equal(
		t,
		"Line one\nLine two\nLine three",
		buffer.Content(),
	)
}

func TestBufferRetentionLimit(t *testing.T) {
	buffer := NewBuffer(3)

	buffer.Append("First")
	buffer.Append("Second")
	buffer.Append("Third")
	buffer.Append("Fourth")
	buffer.Append("Fifth")

	require.Equal(t, 3, buffer.Count())

	require.Equal(
		t,
		[]string{"Third", "Fourth", "Fifth"},
		buffer.Entries(),
	)
}

func TestBufferSingleEntryLimit(t *testing.T) {
	buffer := NewBuffer(1)

	buffer.Append("Old output")
	buffer.Append("New output")

	require.Equal(t, 1, buffer.Count())
	require.Equal(t, "New output", buffer.Content())
}

func TestBufferClear(t *testing.T) {
	buffer := NewBuffer(10)

	buffer.Append("First")
	buffer.Append("Second")

	buffer.Clear()

	require.True(t, buffer.IsEmpty())
	require.Zero(t, buffer.Count())
	require.Empty(t, buffer.Content())
	require.Empty(t, buffer.Entries())
	require.Equal(t, 10, buffer.MaxEntries())
}

func TestBufferRepeatedClear(t *testing.T) {
	buffer := NewBuffer(10)

	buffer.Append("Temporary output")

	buffer.Clear()
	buffer.Clear()
	buffer.Clear()

	require.True(t, buffer.IsEmpty())
	require.Empty(t, buffer.Content())
}

func TestBufferReuseAfterClear(t *testing.T) {
	buffer := NewBuffer(10)

	buffer.Append("Old output")
	buffer.Clear()
	buffer.Append("New output")

	require.Equal(t, 1, buffer.Count())
	require.Equal(t, "New output", buffer.Content())
}

func TestBufferEntriesDefensiveCopy(t *testing.T) {
	buffer := NewBuffer(10)

	buffer.Append("Original output")

	entries := buffer.Entries()
	entries[0] = "Modified output"

	require.Equal(
		t,
		"Original output",
		buffer.Content(),
	)
}

func TestBufferUnicodeContent(t *testing.T) {
	buffer := NewBuffer(10)

	content := "● ─── ⠿ 日本語"

	buffer.Append(content)

	require.Equal(t, content, buffer.Content())
}

func TestBufferStyledContent(t *testing.T) {
	buffer := NewBuffer(10)

	content := "\x1b[35mSorty CLI\x1b[0m"

	buffer.Append(content)

	require.Equal(t, content, buffer.Content())
}

func TestBufferEmptyEntry(t *testing.T) {
	buffer := NewBuffer(10)

	buffer.Append("First")
	buffer.Append("")
	buffer.Append("Third")

	require.Equal(t, 3, buffer.Count())

	require.Equal(
		t,
		"First\n\nThird",
		buffer.Content(),
	)
}
