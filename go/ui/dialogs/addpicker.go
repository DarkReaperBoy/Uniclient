package dialogs

type AddPickerRowInput struct {
	Platform string
	Label    string
}

type AddPickerRowView struct {
	Platform string
	Label    string
	Rect     Rect
}

type AddPickerView struct {
	Open  bool
	WinW  int
	WinH  int
	X     int
	Y     int
	W     int
	H     int
	Title string
	Error string
	Rows  []AddPickerRowView
}

const (
	AddPickerCardWidth     = 440
	AddPickerSideMargin    = 24
	AddPickerPadTop        = 14
	AddPickerTitleHeight   = 26
	AddPickerDividerGap    = 10
	AddPickerDividerToRows = 8
	AddPickerRowHeight     = 44
	AddPickerErrorH        = 26
	AddPickerPadBottom     = 12
)

func ComputeAddPicker(winW, winH int, rows []AddPickerRowInput, hasError bool) AddPickerView {
	w := winW - 2*AddPickerSideMargin
	if w > AddPickerCardWidth {
		w = AddPickerCardWidth
	}
	if w < 220 {
		w = 220
	}
	height := AddPickerPadTop + AddPickerTitleHeight + AddPickerDividerGap + 1 + AddPickerDividerToRows + len(rows)*AddPickerRowHeight + AddPickerPadBottom
	if hasError {
		height += AddPickerErrorH + 4
	}
	x := (winW - w) / 2
	y := (winH - height) / 2
	if y < 0 {
		y = 0
	}
	v := AddPickerView{
		Open: true, WinW: winW, WinH: winH, X: x, Y: y, W: w, H: height, Title: "Add an account",
	}
	rowY := y + AddPickerPadTop + AddPickerTitleHeight + AddPickerDividerGap + 1 + AddPickerDividerToRows
	v.Rows = make([]AddPickerRowView, 0, len(rows))
	for _, r := range rows {
		v.Rows = append(v.Rows, AddPickerRowView{
			Platform: r.Platform,
			Label:    r.Label,
			Rect:     Rect{X: x, Y: rowY, W: w, H: AddPickerRowHeight},
		})
		rowY += AddPickerRowHeight
	}
	return v
}

func (v AddPickerView) CloseButtonRect() Rect {
	return Rect{X: v.X + v.W - 52, Y: v.Y + 6, W: 40, H: 28}
}

func (v AddPickerView) TitleRect() Rect {
	return Rect{X: v.X + 20, Y: v.Y + 12, W: v.W - 80, H: 26}
}

func (v AddPickerView) DividerRect() Rect {
	return Rect{X: v.X + 16, Y: v.Y + AddPickerPadTop + AddPickerTitleHeight + AddPickerDividerGap/2, W: v.W - 32, H: 1}
}

func (v AddPickerView) ErrorRect() Rect {
	if v.Error == "" {
		return Rect{}
	}
	y := v.Y + AddPickerPadTop + AddPickerTitleHeight + AddPickerDividerGap + 1 + AddPickerDividerToRows + len(v.Rows)*AddPickerRowHeight + 4
	return Rect{X: v.X + 20, Y: y, W: v.W - 40, H: AddPickerErrorH}
}

func (v AddPickerView) ActionAt(x, y int) string {
	if !v.Open {
		return ""
	}
	c := v.CloseButtonRect()
	if x >= c.X && x < c.X+c.W && y >= c.Y && y < c.Y+c.H {
		return "close"
	}
	for _, r := range v.Rows {
		if x >= r.Rect.X && x < r.Rect.X+r.Rect.W && y >= r.Rect.Y && y < r.Rect.Y+r.Rect.H {
			return r.Platform
		}
	}
	if x >= v.X && x < v.X+v.W && y >= v.Y && y < v.Y+v.H {
		return ""
	}
	return "close"
}
