package app

import (
	"strings"

	"uniclient/ui/dialogs"
	"uniclient/ui/tokens"
)

const AddAccountRowLabel = "Add account"
const AddPickerTitle      = "Add an account"

type PlatformInfo struct {
	ID    string
	Label string
}

var platformDisplayNames map[string]string = map[string]string{
	"telegram":   "Telegram",
	"matrix":     "Matrix",
	"irc":        "IRC",
	"xmpp":       "XMPP",
	"github":     "GitHub",
	"bale":       "Bale",
	"deltachat":  "Delta Chat",
	"teamspeak":  "TeamSpeak",
	"mumble":     "Mumble",
}

func BuildPlatforms(ids []string) []PlatformInfo {
	out := make([]PlatformInfo, 0, len(ids))
	for _, id := range ids {
		label := platformDisplayNames[id]
		if label == "" && id != "" {
			label = strings.ToUpper(id[:1]) + id[1:]
		}
		if label == "" {
			continue
		}
		out = append(out, PlatformInfo{ID: id, Label: label})
	}
	return out
}

type AddPickerState struct {
	Open            bool
	Error           string
	PendingPlatform string
}

func (m Model) AddPickerOpen() bool { return m.AddPicker.Open }

func (m Model) AddPickerProjection() dialogs.AddPickerView {
	if !m.AddPicker.Open {
		return dialogs.AddPickerView{}
	}
	inputs := make([]dialogs.AddPickerRowInput, 0, len(m.platformLabels))
	for _, p := range m.platformLabels {
		inputs = append(inputs, dialogs.AddPickerRowInput{Platform: p.ID, Label: p.Label})
	}
	v := dialogs.ComputeAddPicker(m.Width, m.Height, inputs, m.AddPicker.Error != "")
	v.Title = AddPickerTitle
	v.Error = m.AddPicker.Error
	return v
}

func (m Model) MenuAddHitAt(x, y int) bool {
	if !m.MenuVisible() {
		return false
	}
	r := dialogs.MenuAddRowRect(m.Height)
	return x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
}

func (m Model) AddPickerActionAt(x, y int) string {
	if !m.AddPicker.Open {
		return ""
	}
	return m.AddPickerProjection().ActionAt(x, y)
}

type MenuAddPressed struct {
	X   int
	Y   int
	Now int
}

func (MenuAddPressed) isMsg() {}

func (m *Model) pressMenuAddRow(msg MenuAddPressed) {
	m.nowMs = msg.Now
	m.searchBlur()
	box := dialogs.MenuAddIconBox(m.Height)
	m.MenuAddPress = true
	m.MenuAddRipple = tokens.RippleState{
		OriginX: msg.X - box.X,
		OriginY: msg.Y - box.Y,
		Started: msg.Now,
	}
}

func (m *Model) releaseMenuAddRow(x, y int, now int) {
	if !m.MenuAddPress {
		return
	}
	m.nowMs = now
	m.MenuAddPress = false
	if m.MenuAddRipple != (tokens.RippleState{}) && !m.MenuAddRipple.Fading {
		m.MenuAddRipple.Fading = true
		m.MenuAddRipple.FadeStarted = now
	}
	r := dialogs.MenuAddRowRect(m.Height)
	inside := x >= r.X && x < r.X+r.W && y >= r.Y && y < r.Y+r.H
	if !inside {
		return
	}
	m.menuSetOpen(false, now)
	m.MenuAddHover = false
	m.AddPicker = AddPickerState{Open: true}
}

func (m *Model) menuAddRippleTick(now int) {
	if m.MenuAddRipple == (tokens.RippleState{}) {
		return
	}
	if m.MenuAddRipple.Fading && now-m.MenuAddRipple.FadeStarted >= tokens.HistoryToDownRippleHideMs {
		m.MenuAddRipple = tokens.RippleState{}
	}
}

type AddPickerRowPressed struct {
	Platform string
	Now      int
}

func (AddPickerRowPressed) isMsg() {}

type AddPickerClosed struct {
	Now int
}

func (AddPickerClosed) isMsg() {}

type AddAccountCompleted struct {
	Platform string
	OK       bool
	Error    string
}

func (AddAccountCompleted) isMsg() {}

func (m Model) WithPlatforms(ids []string) Model {
	m.platformLabels = BuildPlatforms(ids)
	return m
}
