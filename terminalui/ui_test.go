// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
package terminalui

import (
	"strings"
	"testing"

	"github.com/gdamore/tcell"
	"github.com/tmasterson/cardgames/generic"
)

func TestNewCommandSpeakerRejectsUnavailableCommand(t *testing.T) {
	if _, err := NewCommandSpeaker("command-that-does-not-exist-cardgames"); err == nil {
		t.Fatal("unavailable speech command was accepted")
	}
}

// testScreen performs the test screen operation.
// It accepts parameters t *testing.T.
// It returns tcell.SimulationScreen.
func testScreen(t *testing.T) tcell.SimulationScreen {
	t.Helper()
	s := tcell.NewSimulationScreen("")
	if s == nil {
		t.Fatal("failed to create screen")
	}
	if err := s.Init(); err != nil {
		t.Fatal(err)
	}
	s.SetSize(20, 8)
	return s
}

// TestMoveFocus tests MoveFocus.
// It accepts parameters t *testing.T.
// It returns no value.
func TestMoveFocus(t *testing.T) {
	focus, message := MoveFocus(2, 1, []int{2, 4, 6}, func(index int) string {
		return strings.TrimPrefix(strings.Repeat("x", index), "")
	})
	if focus != 4 || message != "Focus: xxxx." {
		t.Fatalf("unexpected focus state: %d %q", focus, message)
	}
}

// TestPutLineClearsAndTruncates tests PutLineClearsAndTruncates.
// It accepts parameters t *testing.T.
// It returns no value.
func TestPutLineClearsAndTruncates(t *testing.T) {
	s := testScreen(t)
	defer s.Fini()
	PutString(s, 0, 1, tcell.StyleDefault, "old text")
	PutLine(s, 1, tcell.StyleDefault, "new text that is too long")
	s.Show()
	contents, width, _ := s.GetContents()
	got := make([]rune, width)
	for i := range got {
		got[i] = contents[width+i].Runes[0]
	}
	if string(got[:20]) != "new text that is too" {
		t.Fatalf("unexpected line %q", string(got))
	}
}

// TestMakeBoxAndShowCard tests MakeBoxAndShowCard.
// It accepts parameters t *testing.T.
// It returns no value.
func TestMakeBoxAndShowCard(t *testing.T) {
	s := testScreen(t)
	defer s.Fini()
	box, err := MakeBox(s, "Test", 1, 1, 8, 4, tcell.StyleDefault)
	if err != nil || box.CardArea != 3 {
		t.Fatalf("unexpected box: %+v %v", box, err)
	}
	ShowCard(s, 2, 2, generic.NewCard("A", "S", "black", 1, 16, false), tcell.StyleDefault, ">", false, true)
	s.Show()
	contents, width, _ := s.GetContents()
	if contents[2*width+3].Runes[0] != '#' {
		t.Fatalf("card back not rendered")
	}
}
