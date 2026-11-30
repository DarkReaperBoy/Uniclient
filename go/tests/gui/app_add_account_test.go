package tests

import (
	"testing"

	. "uniclient/ui/app"
	"uniclient/ui/dialogs"
	"uniclient/ui/tokens"
)

var addPlatformIDs = []string{"telegram", "github"}

func addRowModel(t *testing.T, now int) Model {
	t.Helper()
	m := menuOpenModel(t, 1000).WithPlatforms(addPlatformIDs)
	return m
}

func TestMenuAddRowPressArmsRipple(t *testing.T) {
	m := addRowModel(t, 1000)
	r := dialogs.MenuAddIconBox(m.Height)
	x, y := r.X+5, r.Y+5
	if !m.MenuAddHitAt(x, y) {
		t.Fatalf("setup: row hit at %d,%d must be true", x, y)
	}
	m, cmd := Update(m, MenuAddPressed{X: x, Y: y, Now: 2000})
	if cmd != nil {
		t.Fatal("pressing the add row must not produce a cmd yet")
	}
	if !m.MenuAddPress {
		t.Fatal("press must arm MenuAddPress")
	}
	if m.MenuAddRipple.OriginX != x-r.X || m.MenuAddRipple.OriginY != y-r.Y {
		t.Fatalf("ripple origin = %d,%d, want box-relative press point (%d,%d)",
			m.MenuAddRipple.OriginX, m.MenuAddRipple.OriginY, x-r.X, y-r.Y)
	}
	if !m.MenuActive() {
		t.Fatal("the add row ripple must drive the tick clock")
	}
	if m.AddPicker.Open {
		t.Fatal("press alone must not open the picker")
	}
}

func TestMenuAddRowReleaseOpensPickerAndClosesDrawer(t *testing.T) {
	m := addRowModel(t, 1000)
	r := dialogs.MenuAddIconBox(m.Height)
	x, y := r.X+5, r.Y+5
	m, _ = Update(m, MenuAddPressed{X: x, Y: y, Now: 2000})
	m, cmd := Update(m, DialogsReleased{X: x, Y: y - tokens.TopBarHeight, Now: 2050})
	if cmd != nil {
		t.Fatal("release on the add row must not produce a cmd yet")
	}
	if !m.AddPicker.Open {
		t.Fatalf("release inside the row must open the picker, got %+v", m.AddPicker)
	}
	if m.Menu.Open {
		t.Fatal("opening the picker must close the drawer")
	}
	if m.MenuAddPress || (m.MenuAddRipple != tokens.RippleState{} && !m.MenuAddRipple.Fading) {
		t.Fatalf("release must clear the add-row press and start fading the ripple: %+v", m.MenuAddRipple)
	}
	if s := View(m); len(s.AddPicker.Rows) != 2 {
		t.Fatalf("picker rows = %d, want 2 (telegram + github)", len(s.AddPicker.Rows))
	}
}

func TestMenuAddRowReleaseOutsideKeepsDrawer(t *testing.T) {
	m := addRowModel(t, 1000)
	r := dialogs.MenuAddIconBox(m.Height)
	x, y := r.X+5, r.Y+5
	m, _ = Update(m, MenuAddPressed{X: x, Y: y, Now: 2000})
	m, cmd := Update(m, DialogsReleased{X: m.Width - 30, Y: m.Height - 10 - tokens.TopBarHeight, Now: 2050})
	if cmd != nil {
		t.Fatal("release outside the row must not produce a cmd yet")
	}
	if !m.Menu.Open {
		t.Fatal("release outside the row must keep the drawer open")
	}
	if m.AddPicker.Open {
		t.Fatal("release outside the row must not open the picker")
	}
	m, _ = Update(m, DialogsTick{Now: 2050 + tokens.HistoryToDownRippleHideMs})
	if m.MenuAddRipple != (tokens.RippleState{}) {
		t.Fatalf("ripple must clear after the fade, got %+v", m.MenuAddRipple)
	}
}

func TestMenuAddRowGeometryPinned(t *testing.T) {
	m := addRowModel(t, 1000)
	r := dialogs.MenuAddRowRect(m.Height)
	y := m.Height - tokens.MainMenuFooterHeightMin - tokens.MainMenuAccountRowHeight
	if r.Y != y || r.W != tokens.MainMenuWidth || r.H != tokens.MainMenuAccountRowHeight {
		t.Fatalf("add row rect = %+v, want Y=%d W=%d H=%d", r, y, tokens.MainMenuWidth, tokens.MainMenuAccountRowHeight)
	}
	icon := dialogs.MenuAddIconBox(m.Height)
	if icon.X < 0 || icon.W != icon.H || icon.Y != y {
		t.Fatalf("icon box = %+v, want a square aligned with the row at Y=%d", icon, y)
	}
}

func TestAddPickerHitRegions(t *testing.T) {
	m := addRowModel(t, 1000)
	r := dialogs.MenuAddIconBox(m.Height)
	x, y := r.X+5, r.Y+5
	m, _ = Update(m, MenuAddPressed{X: x, Y: y, Now: 2000})
	m, _ = Update(m, DialogsReleased{X: x, Y: y - tokens.TopBarHeight, Now: 2050})
	if !m.AddPicker.Open {
		t.Fatal("setup: picker must be open after the row release")
	}
	s := View(m)
	v := s.AddPicker
	if len(v.Rows) != 2 || v.Title == "" {
		t.Fatalf("projection = %+v, want 2 rows and a title", v)
	}
	rowRect := v.Rows[0].Rect
	if got := m.AddPickerActionAt(rowRect.X+10, rowRect.Y+5); got != "telegram" {
		t.Fatalf("first row hit = %q, want telegram", got)
	}
	if got := m.AddPickerActionAt(rowRect.X+10, rowRect.Y+rowRect.H-1); got != "telegram" {
		t.Fatalf("first row bottom edge hit = %q, want telegram", got)
	}
	if got := m.AddPickerActionAt(v.CloseButtonRect().X+5, v.CloseButtonRect().Y+5); got != "close" {
		t.Fatalf("close button hit = %q, want close", got)
	}
	if got := m.AddPickerActionAt(v.WinW-10, 20); got != "close" {
		t.Fatalf("backdrop hit = %q, want close", got)
	}
	titleBox := v.TitleRect()
	if got := m.AddPickerActionAt(titleBox.X+40, titleBox.Y+4); got != "" {
		t.Fatalf("title region must be non-interactive (swallowed), got %q", got)
	}
}

func TestAddPickerRowPressedCallsPortAndClosesOnSuccess(t *testing.T) {
	m := addRowModel(t, 1000).WithPlatforms(addPlatformIDs)
	r := dialogs.MenuAddIconBox(m.Height)
	x, y := r.X+5, r.Y+5
	m, _ = Update(m, MenuAddPressed{X: x, Y: y, Now: 2000})
	m, _ = Update(m, DialogsReleased{X: x, Y: y - tokens.TopBarHeight, Now: 2050})
	p := &fakeChatPort{ok: true, addOk: true}
	m = m.WithPort(p)
	m, cmd := Update(m, AddPickerRowPressed{Platform: "telegram", Now: 2100})
	if cmd == nil {
		t.Fatal("pressing a picker row must produce a cmd")
	}
	if m.AddPicker.PendingPlatform != "telegram" {
		t.Fatalf("pending platform = %q, want telegram (guard against double-submit)", m.AddPicker.PendingPlatform)
	}
	m2, _ := Update(m, cmd())
	if p.addedPlatform != "telegram" {
		t.Fatalf("port called with %q, want telegram", p.addedPlatform)
	}
	if m2.AddPicker.Open {
		t.Fatal("successful add must close the picker")
	}
	if m2.AddPicker.Error != "" || m2.AddPicker.PendingPlatform != "" {
		t.Fatalf("success state = %+v, want clean picker", m2.AddPicker)
	}
}

func TestAddPickerRowPressedFailureStaysOpenWithError(t *testing.T) {
	m := addRowModel(t, 1000).WithPlatforms(addPlatformIDs)
	r := dialogs.MenuAddIconBox(m.Height)
	x, y := r.X+5, r.Y+5
	m, _ = Update(m, MenuAddPressed{X: x, Y: y, Now: 2000})
	m, _ = Update(m, DialogsReleased{X: x, Y: y - tokens.TopBarHeight, Now: 2050})
	p := &fakeChatPort{ok: true, addOk: false}
	m = m.WithPort(p)
	m, cmd := Update(m, AddPickerRowPressed{Platform: "github", Now: 2100})
	if cmd == nil {
		t.Fatal("pressing a picker row must produce a cmd")
	}
	m2, _ := Update(m, cmd())
	if !m2.AddPicker.Open {
		t.Fatal("failed add must keep the picker open")
	}
	if m2.AddPicker.Error == "" {
		t.Fatal("failed add must carry an error message")
	}
	if m2.AddPicker.PendingPlatform != "" {
		t.Fatalf("failure must clear the pending platform (double-submit guard resets), got %q", m2.AddPicker.PendingPlatform)
	}
	if p.addedPlatform != "github" {
		t.Fatalf("port called with %q, want github", p.addedPlatform)
	}
}
