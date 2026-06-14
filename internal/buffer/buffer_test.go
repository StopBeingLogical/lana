package buffer

import (
	"testing"
)

func TestNewBuffer(t *testing.T) {
	buf := New(10)
	if buf.Filename() != "" {
		t.Errorf("expected empty filename, got %s", buf.Filename())
	}
	if len(buf.Lines()) != 1 {
		t.Errorf("expected 1 line, got %d", len(buf.Lines()))
	}
}

func TestInsertChar(t *testing.T) {
	buf := New(10)
	buf.InsertChar('a')
	buf.InsertChar('b')
	buf.InsertChar('c')

	if len(buf.Lines()) != 1 {
		t.Errorf("expected 1 line, got %d", len(buf.Lines()))
	}
	if buf.Lines()[0] != "abc" {
		t.Errorf("expected 'abc', got '%s'", buf.Lines()[0])
	}
}

func TestInsertLine(t *testing.T) {
	buf := New(10)
	buf.InsertLine()
	buf.InsertChar('a')

	if len(buf.Lines()) != 2 {
		t.Errorf("expected 2 lines, got %d", len(buf.Lines()))
	}
	if buf.Lines()[1] != "a" {
		t.Errorf("expected line 2 to be 'a', got '%s'", buf.Lines()[1])
	}
}

func TestDeleteLeft(t *testing.T) {
	buf := New(10)
	buf.InsertChar('a')
	buf.InsertChar('b')
	buf.DeleteLeft()

	if buf.Lines()[0] != "a" {
		t.Errorf("expected 'a', got '%s'", buf.Lines()[0])
	}
}

func TestForwardSearch(t *testing.T) {
	buf := New(10)
	buf.SetLines([]string{"hello world", "hello there", "goodbye"})

	result := buf.ForwardSearch("hello")
	if !result.Found {
		t.Error("expected to find 'hello'")
	}
	if result.Line != 0 {
		t.Errorf("expected line 0, got %d", result.Line)
	}
	if result.Col != 0 {
		t.Errorf("expected col 0, got %d", result.Col)
	}
}

func TestForwardSearchNotFound(t *testing.T) {
	buf := New(10)
	buf.SetLines([]string{"hello", "world"})

	result := buf.ForwardSearch("xyz")
	if result.Found {
		t.Error("expected not to find 'xyz'")
	}
}

func TestReplaceFirst(t *testing.T) {
	buf := New(10)
	buf.SetLines([]string{"hello world", "hello there"})

	success, _ := buf.ReplaceFirst("world", "universe")
	if !success {
		t.Error("expected replace to succeed")
	}
	if buf.Lines()[0] != "hello universe" {
		t.Errorf("expected 'hello universe', got '%s'", buf.Lines()[0])
	}
}

func TestReplaceAll(t *testing.T) {
	buf := New(10)
	buf.SetLines([]string{"hello world", "hello there", "hello friend"})

	count := buf.ReplaceAll("hello", "hi")
	if count != 3 {
		t.Errorf("expected 3 replacements, got %d", count)
	}
	if buf.Lines()[0] != "hi world" {
		t.Errorf("expected 'hi world', got '%s'", buf.Lines()[0])
	}
}

func TestCountMatches(t *testing.T) {
	buf := New(10)
	buf.SetLines([]string{"hello world", "hello there", "goodbye"})

	count := buf.CountMatches("hello")
	if count != 2 {
		t.Errorf("expected 2 matches, got %d", count)
	}
}

func TestHasMatch(t *testing.T) {
	buf := New(10)
	buf.SetLines([]string{"hello", "world"})

	if !buf.HasMatch("hello") {
		t.Error("expected to find 'hello'")
	}
	if buf.HasMatch("xyz") {
		t.Error("expected not to find 'xyz'")
	}
}

func TestUndo(t *testing.T) {
	buf := New(10)
	buf.InsertChar('a')
	buf.InsertChar('b')

	// After insert 'a' then 'b', buffer is "ab"
	// Snapshot stack: [{"a"}, {"ab"}], pos=1
	buf.Undo()
	// pos=0, peek → {"a"}
	if buf.Lines()[0] != "a" {
		t.Errorf("expected 'a' after undo, got '%s'", buf.Lines()[0])
	}
}

func TestRedo(t *testing.T) {
	buf := New(10)
	buf.InsertChar('a')
	buf.InsertChar('b')

	buf.Undo()
	buf.Redo()
	if buf.Lines()[0] != "ab" {
		t.Errorf("expected 'ab' after redo, got '%s'", buf.Lines()[0])
	}
}

func TestCursorPosition(t *testing.T) {
	buf := New(10)
	buf.InsertChar('a')
	buf.InsertChar('b')

	pos := buf.CursorPosition()
	if pos.Line != 0 {
		t.Errorf("expected line 0, got %d", pos.Line)
	}
	if pos.Col != 2 {
		t.Errorf("expected col 2, got %d", pos.Col)
	}
}

func TestMoveCursor(t *testing.T) {
	buf := New(10)
	buf.SetLines([]string{"line1", "line2", "line3"})

	buf.MoveCursorDown()
	buf.MoveCursorDown()
	pos := buf.CursorPosition()
	if pos.Line != 2 {
		t.Errorf("expected line 2 after 2 down moves, got %d", pos.Line)
	}
}
