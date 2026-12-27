package shell

import "fmt"

const historyLimit = 100

type commandHistory struct {
	entries []string
	offset  int // Distance from the draft, which is always at zero.
	draft   string
	cursor  int
}

func (h *commandHistory) reset() {
	h.offset, h.draft, h.cursor = 0, "", 0
}

func (h *commandHistory) record(line string) {
	h.reset()
	if len(h.entries) == historyLimit {
		h.entries = h.entries[1:]
	}
	h.entries = append(h.entries, line)
}

func (h commandHistory) lines() []string {
	if len(h.entries) == 0 {
		return []string{"No previous commands this session."}
	}
	lines := make([]string, len(h.entries))
	for i, line := range h.entries {
		lines[i] = fmt.Sprintf("%3d  %s", i+1, line)
	}
	return lines
}

func (m *Model) recall(older bool) {
	h := &m.history
	if older {
		if h.offset == len(h.entries) {
			return
		}
		if h.offset == 0 {
			h.draft, h.cursor = m.input.Value(), m.input.Position()
		}
		h.offset++
	} else {
		if h.offset == 0 {
			return
		}
		h.offset--
	}
	if h.offset == 0 {
		m.input.SetValue(h.draft)
		m.input.SetCursor(h.cursor)
	} else {
		m.input.SetValue(h.entries[len(h.entries)-h.offset])
		m.input.CursorEnd()
	}
	m.setPrompt("")
}
