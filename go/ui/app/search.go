package app

import (
	"unicode/utf8"

	"uniclient/ui/dialogs"
	"uniclient/ui/tokens"
)

type SearchState struct {
	Text        string
	Cursor      int
	Focused     bool
	CursorOn    bool
	NextBlinkAt int
	Placeholder string
}

type DialogsHeaderPressed struct {
	X   int
	Y   int
	Now int
}

func (DialogsHeaderPressed) isMsg() {}

type SearchTyped struct {
	Text string
	Now  int
}

func (SearchTyped) isMsg() {}

type SearchBackspace struct {
	Now int
}

func (SearchBackspace) isMsg() {}

type SearchReplace struct {
	Start int
	End   int
	Text  string
	Now   int
}

func (SearchReplace) isMsg() {}

type SearchFocusLost struct{}

func (SearchFocusLost) isMsg() {}

func (m *Model) searchFocus(now int) {
	m.Search.Focused = true
	m.Search.CursorOn = true
	m.Search.NextBlinkAt = now + tokens.CursorFlashTimeMs/2
	m.ChatCompose.Focused = false
	m.ChatCompose.CursorOn = false
}

func (m *Model) searchBlur() {
	m.Search.Focused = false
	m.Search.CursorOn = false
}

func (m *Model) pressDialogsHeader(msg DialogsHeaderPressed) {
	m.nowMs = msg.Now
	if dialogs.HeaderToggleHit(m.Columns().Dialogs, msg.X, msg.Y) {
		m.pressMenuToggle(msg.X, msg.Y, msg.Now)
		return
	}
	if dialogs.HeaderFieldHit(m.Columns().Dialogs, msg.X, msg.Y) {
		m.searchFocus(msg.Now)
		return
	}
	m.searchBlur()
}

func (m *Model) searchReplace(msg SearchReplace) {
	m.nowMs = msg.Now
	runes := []rune(m.Search.Text)
	lo, hi := clampRange(msg.Start, msg.End, len(runes))
	ins := []rune(msg.Text)
	out := make([]rune, 0, len(runes)-(hi-lo)+len(ins))
	out = append(out, runes[:lo]...)
	out = append(out, ins...)
	out = append(out, runes[hi:]...)
	m.Search.Text = string(out)
	m.Search.Cursor = len(string(out[:lo+len(ins)]))
	m.resetSearchGlobalOnText(msg.Now)
	m.reprojectDialogRows()
}

func (m *Model) searchTyped(msg SearchTyped) {
	m.nowMs = msg.Now
	m.Search.Text = m.Search.Text[:m.Search.Cursor] + msg.Text + m.Search.Text[m.Search.Cursor:]
	m.Search.Cursor += len(msg.Text)
	m.resetSearchGlobalOnText(msg.Now)
	m.reprojectDialogRows()
}

func (m *Model) searchBackspace(msg SearchBackspace) {
	m.nowMs = msg.Now
	if m.Search.Cursor == 0 {
		return
	}
	_, size := utf8.DecodeLastRuneInString(m.Search.Text[:m.Search.Cursor])
	m.Search.Text = m.Search.Text[:m.Search.Cursor-size] + m.Search.Text[m.Search.Cursor:]
	m.Search.Cursor -= size
	m.resetSearchGlobalOnText(msg.Now)
	m.reprojectDialogRows()
}

func (m *Model) searchBlinkTick(now int) {
	if !m.Search.Focused || now < m.Search.NextBlinkAt {
		return
	}
	m.Search.NextBlinkAt = now + tokens.CursorFlashTimeMs/2
	m.Search.CursorOn = !m.Search.CursorOn
}

func (m Model) SearchBlinkActive() bool {
	return m.Search.Focused
}
