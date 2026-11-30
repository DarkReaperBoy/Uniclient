package tests

import (
	"testing"

	"gioui.org/io/key"

	. "uniclient/ui/app"
)

func TestChatComposeRangeReplaceJourney(t *testing.T) {
	m := composeModel(t, 400, 600)
	m = typeString(t, m, "hello world foo bar baz")
	if m.ChatCompose.Cursor != 23 || m.ChatCompose.Anchor != 23 {
		t.Fatalf("typed = %q cursor %d anchor %d", m.ChatCompose.Text, m.ChatCompose.Cursor, m.ChatCompose.Anchor)
	}
	m, _ = Update(m, ChatComposeReplace{Start: 6, End: 11, Text: "goodbye", Now: 1000})
	if m.ChatCompose.Text != "hello goodbye foo bar baz" {
		t.Fatalf("replace = %q", m.ChatCompose.Text)
	}
	if m.ChatCompose.Cursor != 13 || m.ChatCompose.Anchor != 13 {
		t.Fatalf("cursor/anchor after replace = %d/%d, want 13/13", m.ChatCompose.Cursor, m.ChatCompose.Anchor)
	}
	m, _ = Update(m, ChatComposeReplace{Start: 14, End: 19, Text: "", Now: 1001})
	if m.ChatCompose.Text != "hello goodbye ar baz" {
		t.Fatalf("delete region = %q", m.ChatCompose.Text)
	}
	if m.ChatCompose.Cursor != 14 || m.ChatCompose.Anchor != 14 {
		t.Fatalf("cursor after delete = %d/%d, want 14/14", m.ChatCompose.Cursor, m.ChatCompose.Anchor)
	}
}

func TestChatComposeRangeReplaceClampsAndSwaps(t *testing.T) {
	m := composeModel(t, 400, 600)
	m = typeString(t, m, "abc")
	m, _ = Update(m, ChatComposeReplace{Start: -4, End: 10, Text: "xy", Now: 1000})
	if m.ChatCompose.Text != "xy" {
		t.Fatalf("clamped replace = %q, want xy (range clamped to [0,3], nothing kept)", m.ChatCompose.Text)
	}
	if m.ChatCompose.Cursor != 2 || m.ChatCompose.Anchor != 2 {
		t.Fatalf("cursor after clamped replace = %d/%d, want 2/2", m.ChatCompose.Cursor, m.ChatCompose.Anchor)
	}
	m = composeModel(t, 400, 600)
	m = typeString(t, m, "abc")
	m, _ = Update(m, ChatComposeReplace{Start: 3, End: 0, Text: "Z", Now: 1000})
	if m.ChatCompose.Text != "Z" {
		t.Fatalf("swapped replace = %q, want Z (range swapped to [0,3], everything replaced)", m.ChatCompose.Text)
	}
	if m.ChatCompose.Cursor != 1 || m.ChatCompose.Anchor != 1 {
		t.Fatalf("cursor after swapped replace = %d/%d, want 1/1", m.ChatCompose.Cursor, m.ChatCompose.Anchor)
	}
}

func TestChatComposeRangeReplaceClearsStaleSelectionFlags(t *testing.T) {
	m := composeModel(t, 400, 600)
	m = typeString(t, m, "hello world foo bar baz")
	m.ChatCompose.WordSelActive = true
	m.ChatCompose.BlockSelActive = true
	m.ChatCompose.WordSelAnchor = 6
	m.ChatCompose.WordSelCursor = 11
	m, _ = Update(m, ChatComposeReplace{Start: 0, End: 5, Text: "h", Now: 1000})
	if m.ChatCompose.WordSelActive || m.ChatCompose.BlockSelActive {
		t.Fatal("replace must clear stale WordSel/BlockSel flags")
	}
	if m.ChatCompose.Text != "h world foo bar baz" {
		t.Fatalf("replace text = %q", m.ChatCompose.Text)
	}
	if m.ChatCompose.Anchor != m.ChatCompose.Cursor || m.ChatCompose.Cursor != 1 {
		t.Fatalf("anchor/cursor after replace = %d/%d, want both 1", m.ChatCompose.Anchor, m.ChatCompose.Cursor)
	}
}

func TestSearchReplaceJourney(t *testing.T) {
	m := composeModel(t, 400, 600)
	m.Search = SearchState{Text: "hello world foo bar baz", Cursor: 23}
	m, _ = Update(m, SearchReplace{Start: 0, End: 5, Text: "h", Now: 1000})
	if m.Search.Text != "h world foo bar baz" {
		t.Fatalf("search replace = %q", m.Search.Text)
	}
	if m.Search.Cursor != 1 {
		t.Fatalf("search cursor = %d, want 1 (byte length of 'h')", m.Search.Cursor)
	}
	m, _ = Update(m, SearchReplace{Start: 22, End: 24, Text: "xyz", Now: 1001})
	if m.Search.Text != "h world foo bar bazxyz" {
		t.Fatalf("append replace = %q", m.Search.Text)
	}
	if m.Search.Cursor != 22 {
		t.Fatalf("search cursor after append = %d, want 22 (bytes of 'h world foo bar bazxyz' prefix up to lo+3 = 19+3 = 22)", m.Search.Cursor)
	}
}

func TestComposeReplaceDispatchesThroughUpdate(t *testing.T) {
	m := composeModel(t, 400, 600)
	m = typeString(t, m, "hello world foo bar baz")
	if msg := ComposeEditMsg(key.EditEvent{Range: key.Range{Start: 6, End: 11}, Text: "goodbye"}, 1000); msg == nil {
		t.Fatal("edit route must map a ranged edit to a msg")
	} else {
		m2, _ := Update(m, msg)
		if m2.ChatCompose.Text != "hello goodbye foo bar baz" {
			t.Fatalf("dispatched replace = %q", m2.ChatCompose.Text)
		}
	}
}
