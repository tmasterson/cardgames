// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/gdamore/tcell"
	"github.com/tmasterson/cardgames/generic"
	"github.com/tmasterson/cardgames/solitaire"
)

// mkTestScreen performs the mk test screen operation.
// It accepts parameters t *testing.T, charset string.
// It returns tcell.SimulationScreen.
func mkTestScreen(t *testing.T, charset string) tcell.SimulationScreen {
	s := tcell.NewSimulationScreen(charset)
	if s == nil {
		t.Fatalf("Failed to get simulation screen")
	}
	if e := s.Init(); e != nil {
		t.Fatalf("Failed to initialize screen: %v", e)
	}
	return s
}

// TestPutString tests PutString.
// It accepts parameters t *testing.T.
// It returns no value.
func TestPutString(t *testing.T) {
	s := mkTestScreen(t, "")
	defer s.Fini()
	putString(s, 1, 1, tcell.StyleDefault, "test")
	s.Show()
	txt, x, y := s.GetContents()
	if len(txt) != x*y {
		t.Errorf("Incorrect size of content: should be %d but was %d", x*y, len(txt))
	}

	var txt2 []byte
	for i := 81; i < 85; i++ {
		txt2 = append(txt2, txt[i].Bytes[0])
	}
	if string(txt2) != "test" {
		t.Errorf("Incorrect string should be test but was %s", txt2)
	}
}

// TestConfigureLogging tests ConfigureLogging.
// It accepts parameters t *testing.T.
// It returns no value.
func TestConfigureLogging(t *testing.T) {
	path := t.TempDir() + "/debug.log"
	closeLog, err := configureLogging(path)
	if err != nil {
		t.Fatalf("configureLogging failed: %v", err)
	}
	debugLogger.Print("test log entry")
	if err := closeLog(); err != nil {
		t.Fatalf("closing log failed: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading log failed: %v", err)
	}
	if !strings.Contains(string(data), "test log entry") {
		t.Fatalf("log entry missing from file: %q", data)
	}
}

// TestMakeBox tests MakeBox.
// It accepts parameters t *testing.T.
// It returns no value.
func TestMakeBox(t *testing.T) {
	s := mkTestScreen(t, "")
	defer s.Fini()
	box, err := makeBox(s, "test", 1, 1, 6, 4, tcell.StyleDefault)
	if err == nil {
		t.Fatalf("Should get and error here")
	}
	box, err = makeBox(s, "test", 1, 1, 8, 4, tcell.StyleDefault)
	if err != nil {
		t.Fatalf("Should not get an error here %s", err)
	}
	s.Show()
	txt, x, y := s.GetContents()
	if len(txt) != x*y {
		t.Errorf("Incorrect size of content: should be %d but was %d", x*y, len(txt))
	}
	if box.leftX != 1 || box.rightX != 8 || box.topY != 1 || box.botY != 4 || box.style != tcell.StyleDefault || box.title != "test" || box.cardArea != 3 {
		t.Errorf("expected 1, 8, 1, 4, %v, test, 3 but was %d %d %d %d %v %s %d", tcell.StyleDefault, box.leftX, box.rightX, box.topY, box.botY, box.style, box.title, box.cardArea)
	}
	w, _ := s.Size()
	topline := box.topY * w
	centerpos := (box.rightX-box.leftX)/2 + topline + box.leftX
	titlepos := centerpos - len("test")/2
	if txt[titlepos].Runes[0] != 't' {
		t.Errorf("expected t but was %c at %d %d", txt[titlepos].Runes[0], titlepos, centerpos)
	}
	if txt[topline+box.leftX].Runes[0] != tcell.RuneULCorner {
		t.Errorf("Expected %c but got %c", tcell.RuneULCorner, txt[topline+box.leftX].Runes[0])
	}
	if txt[topline+box.leftX+box.rightX-1].Runes[0] != tcell.RuneURCorner {
		t.Errorf("Expected %c but got %c", tcell.RuneURCorner, txt[topline+box.leftX+box.rightX-1].Runes[0])
	}
	botline := box.botY * w
	if txt[botline+box.leftX].Runes[0] != tcell.RuneLLCorner {
		t.Errorf("Expected %c but got %c", tcell.RuneLLCorner, txt[botline+box.leftX].Runes[0])
	}
	if txt[botline+box.leftX+box.rightX-1].Runes[0] != tcell.RuneLRCorner {
		t.Errorf("Expected %c but got %c", tcell.RuneLRCorner, txt[botline+box.leftX+box.rightX-1].Runes[0])
	}
}

// TestDrawScreen tests DrawScreen.
// It accepts parameters t *testing.T.
// It returns no value.
func TestDrawScreen(t *testing.T) {
	s := mkTestScreen(t, "")
	defer s.Fini()
	s.SetSize(30, 10)
	_, err := drawScreen(s, tcell.StyleDefault, 3)
	if err == nil {
		t.Errorf("Expected an error here")
	}

	s.SetSize(80, 25)
	layout, err := drawScreen(s, tcell.StyleDefault, 3)
	if err != nil {
		t.Errorf("There should be no errors")
	}
	if layout.waste.leftX != 0 || layout.foundations[0].leftX != 12 || layout.foundations[3].rightX != 39 {
		t.Errorf("screen layout changed: waste=%+v foundations=%+v", layout.waste, layout.foundations)
	}

	s.SetSize(40, 21)
	layout, err = drawScreen(s, tcell.StyleDefault, 3)
	if err != nil {
		t.Fatalf("compact layout should fit the minimum size: %v", err)
	}
	if layout.tableau.botY != 16 {
		t.Errorf("compact tableau height changed: got bottom row %d, want 16", layout.tableau.botY)
	}

	s.SetSize(39, 21)
	if _, err = drawScreen(s, tcell.StyleDefault, 3); err == nil {
		t.Error("expected an error below the compact minimum width")
	}
}

// TestUIFocusAndSelection tests UIFocusAndSelection.
// It accepts parameters t *testing.T.
// It returns no value.
func TestUIFocusAndSelection(t *testing.T) {
	g := &game{
		stacks: make([]solitaire.Pile, pileCount),
		move:   move{from: -1, to: -1},
	}
	g.stacks[0].Ptype = solitaire.Tableau
	g.stacks[0].Cards = []generic.Card{
		generic.NewCard("Q", "H", "red", 12, 8, true),
	}
	g.stacks[1].Ptype = solitaire.Tableau
	g.stacks[1].Cards = []generic.Card{
		generic.NewCard("K", "S", "black", 13, 16, true),
	}
	ui := newUIState()
	ui.focus = 0

	handleUIKey(tcell.NewEventKey(tcell.KeyEnter, ' ', tcell.ModNone), g, &ui)
	if ui.selected != 0 || !strings.Contains(ui.message, "Selected Tableau 1") {
		t.Fatalf("selection was not announced: %+v", ui)
	}
	ui.focus = 1
	handleUIKey(tcell.NewEventKey(tcell.KeyEnter, ' ', tcell.ModNone), g, &ui)
	if ui.selected != -1 || len(g.stacks[0].Cards) != 0 || len(g.stacks[1].Cards) != 2 {
		t.Fatalf("selection move failed: ui=%+v source=%d target=%d", ui, len(g.stacks[0].Cards), len(g.stacks[1].Cards))
	}
	if !strings.Contains(ui.message, "Moved cards from Tableau 1 to Tableau 2") {
		t.Fatalf("successful move was not announced: %q", ui.message)
	}
}

func TestUISelectionMovesRequestedTableauSuffix(t *testing.T) {
	g := &game{
		stacks: make([]solitaire.Pile, pileCount),
		move:   move{from: -1, to: -1},
	}
	g.stacks[0] = solitaire.Pile{
		Ptype:       solitaire.Tableau,
		Firstfaceup: 1,
		Stack: generic.Stack{Cards: []generic.Card{
			generic.NewCard("K", "S", "black", 13, 16, false),
			generic.NewCard("Q", "H", "red", 12, 8, true),
			generic.NewCard("J", "S", "black", 11, 16, true),
		}},
	}
	g.stacks[1] = solitaire.Pile{
		Ptype: solitaire.Tableau,
		Stack: generic.Stack{Cards: []generic.Card{
			generic.NewCard("K", "C", "black", 13, 2, true),
		}},
	}
	ui := newUIState()
	ui.focus = 0

	handleUIKey(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), g, &ui)
	handleUIKey(tcell.NewEventKey(tcell.KeyRune, '2', tcell.ModNone), g, &ui)
	ui.focus = 1
	handleUIKey(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), g, &ui)

	if len(g.stacks[0].Cards) != 1 || len(g.stacks[1].Cards) != 3 {
		t.Fatalf("partial move failed: source=%d target=%d message=%q", len(g.stacks[0].Cards), len(g.stacks[1].Cards), ui.message)
	}
	if g.stacks[0].Firstfaceup != 0 || !g.stacks[0].Cards[0].Faceup {
		t.Fatalf("source card was not revealed: firstfaceup=%d faceup=%t", g.stacks[0].Firstfaceup, g.stacks[0].Cards[0].Faceup)
	}
}

type testSpeaker struct {
	messages []string
	err      error
}

func (s *testSpeaker) Speak(text string) error {
	s.messages = append(s.messages, text)
	return s.err
}

func TestCommandOptionsSupportSelfVoicing(t *testing.T) {
	options, err := parseCommandOptions([]string{"-v", "1", "-voice", "-voice-command", "say"})
	if err != nil {
		t.Fatalf("parseCommandOptions returned an error: %v", err)
	}
	if options.variant != 1 || !options.voice || options.voiceCommand != "say" {
		t.Fatalf("unexpected options: %+v", options)
	}
	if _, err := parseCommandOptions([]string{"-v", "2"}); err == nil {
		t.Fatal("invalid variant was accepted")
	}
}

func TestSelfVoicingAnnouncesStatusChanges(t *testing.T) {
	speaker := &testSpeaker{}
	voice := &voiceAnnouncer{speaker: speaker}
	g := newGameWithDeck(1, generic.NewDeck())
	ui := newUIState()

	handleUIKeyWithVoice(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), g, &ui, voice)
	if len(speaker.messages) != 1 || !strings.Contains(speaker.messages[0], "Focus: Tableau 2.") ||
		!strings.Contains(speaker.messages[0], "Tableau 2:") {
		t.Fatalf("unexpected focus announcement: %#v", speaker.messages)
	}

	handleUIKeyWithVoice(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), g, &ui, voice)
	if len(speaker.messages) != 2 || speaker.messages[1] != "Selected Tableau 2. Choose a destination." {
		t.Fatalf("unexpected selection announcement: %#v", speaker.messages)
	}
}

func TestFocusedCardsSpeechReadsFaceUpCards(t *testing.T) {
	g := &game{stacks: make([]solitaire.Pile, pileCount)}
	g.stacks[0] = solitaire.Pile{
		Stack: generic.Stack{Cards: []generic.Card{
			generic.NewCard("K", "S", "black", 13, 16, false),
			generic.NewCard("Q", "H", "red", 12, 8, true),
			generic.NewCard("J", "C", "black", 11, 16, true),
		}},
		Firstfaceup: 1,
		Ptype:       solitaire.Tableau,
	}
	if got := focusedCardsSpeech(g, 0); got != "Tableau 1: Queen of Hearts, Jack of Clubs." {
		t.Fatalf("unexpected face-up card speech: %q", got)
	}
}

func TestSelfVoicingCanBeDisabled(t *testing.T) {
	speaker := &testSpeaker{}
	g := newGameWithDeck(1, generic.NewDeck())
	ui := newUIState()

	handleUIKeyWithVoice(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), g, &ui, nil)
	if len(speaker.messages) != 0 {
		t.Fatalf("disabled self-voicing produced announcements: %#v", speaker.messages)
	}
}

func TestSelfVoicingBackendFailureIsReported(t *testing.T) {
	speaker := &testSpeaker{err: errors.New("backend down")}
	voice := &voiceAnnouncer{speaker: speaker}
	g := newGameWithDeck(1, generic.NewDeck())
	ui := newUIState()

	handleUIKeyWithVoice(tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone), g, &ui, voice)
	if voice.speaker != nil {
		t.Fatal("failed speech backend was not disabled")
	}
	if !strings.Contains(ui.message, "Self-voicing error: backend down") {
		t.Fatalf("speech failure was not reported: %q", ui.message)
	}
}

func TestPlayGamePassesVoiceToInputHandling(t *testing.T) {
	s := mkTestScreen(t, "")
	defer s.Fini()
	s.SetSize(80, 25)
	layout, err := drawScreen(s, tcell.StyleDefault, 1)
	if err != nil {
		t.Fatalf("drawScreen failed: %v", err)
	}
	for _, event := range []*tcell.EventKey{
		tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, 'Q', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyRune, 'Q', tcell.ModNone),
		tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone),
	} {
		if err := s.PostEvent(event); err != nil {
			t.Fatalf("posting event failed: %v", err)
		}
	}
	speaker := &testSpeaker{}
	voice := &voiceAnnouncer{speaker: speaker}
	playGame(s, tcell.StyleDefault, 1, layout, voice)
	if len(speaker.messages) == 0 || speaker.messages[0] != "Select a pile with Enter or move focus with arrows/hjkl." {
		t.Fatalf("startup announcement missing: %#v", speaker.messages)
	}
	if !strings.Contains(strings.Join(speaker.messages, "\n"), "Focus: Tableau 2.") {
		t.Fatalf("cursor movement was not announced: %#v", speaker.messages)
	}
}

// TestUIInvalidMoveMessage tests UIInvalidMoveMessage.
// It accepts parameters t *testing.T.
// It returns no value.
func TestUIInvalidMoveMessage(t *testing.T) {
	g := &game{
		stacks: make([]solitaire.Pile, pileCount),
		move:   move{from: -1, to: -1},
	}
	g.stacks[0].Ptype = solitaire.Tableau
	g.stacks[0].Cards = []generic.Card{
		generic.NewCard("2", "H", "red", 2, 8, true),
	}
	g.stacks[1].Ptype = solitaire.Tableau
	g.stacks[1].Cards = []generic.Card{
		generic.NewCard("K", "S", "black", 13, 16, true),
	}
	ui := newUIState()
	ui.focus = 0
	handleUIKey(tcell.NewEventKey(tcell.KeyEnter, ' ', tcell.ModNone), g, &ui)
	ui.focus = 1
	handleUIKey(tcell.NewEventKey(tcell.KeyEnter, ' ', tcell.ModNone), g, &ui)
	if ui.selected != 0 || !strings.Contains(ui.message, "Invalid move from Tableau 1 to Tableau 2") {
		t.Fatalf("invalid move was not retained and announced: ui=%+v", ui)
	}
}

// TestUIKeyActionsAndEndScreen tests UIKeyActionsAndEndScreen.
// It accepts parameters t *testing.T.
// It returns no value.
func TestUIKeyActionsAndEndScreen(t *testing.T) {
	g := newGameWithDeck(1, generic.NewDeck())
	ui := newUIState()

	handleUIKey(tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone), g, &ui)
	if !ui.help {
		t.Fatal("help was not opened")
	}
	handleUIKey(tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone), g, &ui)
	if ui.help {
		t.Fatal("help was not closed")
	}
	handleUIKey(tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModNone), g, &ui)
	if len(g.stacks[wastePile].Cards) != 2 {
		t.Fatalf("space did not deal one card: waste has %d cards", len(g.stacks[wastePile].Cards))
	}
	handleUIKey(tcell.NewEventKey(tcell.KeyRune, 'Q', tcell.ModNone), g, &ui)
	if !ui.confirm || ui.quit {
		t.Fatalf("quit confirmation state = %+v", ui)
	}
	handleUIKey(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone), g, &ui)
	if ui.confirm || ui.quit {
		t.Fatalf("quit cancellation state = %+v", ui)
	}

	s := mkTestScreen(t, "")
	defer s.Fini()
	s.SetSize(80, 25)
	if err := s.PostEvent(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone)); err != nil {
		t.Fatalf("posting end-screen event failed: %v", err)
	}
	showEndScreen(s, tcell.StyleDefault, "finished")
	contents, _, _ := s.GetContents()
	var rendered strings.Builder
	for _, cell := range contents {
		rendered.WriteString(string(cell.Runes))
	}
	if !strings.Contains(rendered.String(), "finished") {
		t.Fatal("end screen message was not rendered")
	}
}

// TestRenderFrameIncludesAccessibleSelectionAndCardBacks tests RenderFrameIncludesAccessibleSelectionAndCardBacks.
// It accepts parameters t *testing.T.
// It returns no value.
func TestRenderFrameIncludesAccessibleSelectionAndCardBacks(t *testing.T) {
	s := mkTestScreen(t, "")
	defer s.Fini()
	s.SetSize(80, 25)
	g := &game{
		stacks: make([]solitaire.Pile, pileCount),
		move:   move{from: -1, to: -1},
		deck:   generic.Deck{Cards: make([]generic.Card, 52)},
	}

	g.stacks[0] = solitaire.Pile{
		Stack: generic.Stack{Cards: []generic.Card{
			generic.NewCard("K", "S", "black", 13, 16, false),
			generic.NewCard("Q", "H", "red", 12, 8, true),
		}},
		Firstfaceup: 1,
		Ptype:       solitaire.Tableau,
	}
	ui := newUIState()
	ui.focus = 0
	ui.selected = 0
	if _, err := renderFrame(s, tcell.StyleDefault, 3, g, ui); err != nil {
		t.Fatalf("renderFrame failed: %v", err)
	}
	contents, _, _ := s.GetContents()
	var rendered strings.Builder
	for _, cell := range contents {
		rendered.WriteString(string(cell.Runes))
	}
	text := rendered.String()
	if !strings.Contains(text, "##") {
		t.Fatal("face-down card was not rendered")
	}
	if !strings.Contains(text, "*##") {
		t.Fatal("selected card marker was not rendered")
	}
	if !strings.Contains(text, "FOCUS: Tableau 1") || !strings.Contains(text, "SELECTED: Tableau 1") {
		t.Fatalf("accessible selection status missing from screen: %q", text)
	}
	g.stacks[0].Cards = nil
	ui.selected = -1
	if _, err := renderFrame(s, tcell.StyleDefault, 3, g, ui); err != nil {
		t.Fatalf("second renderFrame failed: %v", err)
	}
	contents, _, _ = s.GetContents()
	rendered.Reset()
	for _, cell := range contents {
		rendered.WriteString(string(cell.Runes))
	}
	if strings.Contains(rendered.String(), "*##") || strings.Contains(rendered.String(), "QH") {
		t.Fatal("stale card content remained after redraw")
	}
}

// TestRenderFramePlacesFocusMarkerAtFaceUpGroup tests RenderFramePlacesFocusMarkerAtFaceUpGroup.
// It accepts parameters t *testing.T.
// It returns no value.
func TestRenderFramePlacesFocusMarkerAtFaceUpGroup(t *testing.T) {
	s := mkTestScreen(t, "")
	defer s.Fini()
	s.SetSize(80, 25)
	g := &game{
		stacks: make([]solitaire.Pile, pileCount),
		move:   move{from: -1, to: -1},
		deck:   generic.Deck{Cards: make([]generic.Card, 52)},
	}
	g.stacks[0] = solitaire.Pile{
		Stack: generic.Stack{Cards: []generic.Card{
			generic.NewCard("K", "S", "black", 13, 16, false),
			generic.NewCard("Q", "H", "red", 12, 8, true),
			generic.NewCard("J", "C", "black", 11, 16, true),
		}},
		Firstfaceup: 1,
		Ptype:       solitaire.Tableau,
	}
	ui := newUIState()
	ui.focus = 0
	if _, err := renderFrame(s, tcell.StyleDefault, 3, g, ui); err != nil {
		t.Fatalf("renderFrame failed: %v", err)
	}

	contents, _, _ := s.GetContents()
	var rendered strings.Builder
	for _, cell := range contents {
		rendered.WriteString(string(cell.Runes))
	}
	text := rendered.String()
	if strings.Contains(text, ">##") {
		t.Fatal("focus marker was placed on a face-down card")
	}
	if !strings.Contains(text, ">QH") {
		t.Fatal("focus marker did not follow the face-up group")
	}
	if strings.Contains(text, ">JC") {
		t.Fatal("focus marker was repeated across the face-up group")
	}
}

func TestRenderFrameKeepsFirstFaceUpCardVisibleInLongTableau(t *testing.T) {
	s := mkTestScreen(t, "")
	defer s.Fini()
	s.SetSize(40, 21)
	g := &game{
		stacks: make([]solitaire.Pile, pileCount),
		move:   move{from: -1, to: -1},
		deck:   generic.Deck{Cards: make([]generic.Card, 52)},
	}
	cards := make([]generic.Card, 15)
	for i := range cards {
		cards[i] = generic.NewCard("9", "C", "black", 9, 2, false)
	}
	cards[12] = generic.NewCard("Q", "H", "red", 12, 8, true)
	cards[13] = generic.NewCard("J", "S", "black", 11, 16, true)
	cards[14] = generic.NewCard("T", "D", "red", 10, 4, true)
	g.stacks[0] = solitaire.Pile{
		Stack:       generic.Stack{Cards: cards},
		Firstfaceup: 12,
		Ptype:       solitaire.Tableau,
	}
	ui := newUIState()
	ui.focus = 0

	if _, err := renderFrame(s, tcell.StyleDefault, 3, g, ui); err != nil {
		t.Fatalf("renderFrame failed: %v", err)
	}
	contents, _, _ := s.GetContents()
	var rendered strings.Builder
	for _, cell := range contents {
		rendered.WriteString(string(cell.Runes))
	}
	if !strings.Contains(rendered.String(), ">QH") {
		t.Fatalf("first face-up card was not visible in long tableau: %q", rendered.String())
	}
}

// TestRenderFramePlacesCursorAtFocusMarker tests RenderFramePlacesCursorAtFocusMarker.
// It accepts parameters t *testing.T.
// It returns no value.
func TestRenderFramePlacesCursorAtFocusMarker(t *testing.T) {
	s := mkTestScreen(t, "")
	defer s.Fini()
	s.SetSize(80, 25)
	g := &game{
		stacks: make([]solitaire.Pile, pileCount),
		move:   move{from: -1, to: -1},
		deck:   generic.Deck{Cards: make([]generic.Card, 52)},
	}
	g.stacks[0] = solitaire.Pile{
		Stack: generic.Stack{Cards: []generic.Card{
			generic.NewCard("K", "S", "black", 13, 16, false),
			generic.NewCard("Q", "H", "red", 12, 8, true),
		}},
		Firstfaceup: 1,
		Ptype:       solitaire.Tableau,
	}
	ui := newUIState()
	ui.focus = 0
	layout, err := renderFrame(s, tcell.StyleDefault, 3, g, ui)
	if err != nil {
		t.Fatalf("renderFrame failed: %v", err)
	}

	x, y, visible := s.GetCursor()
	wantX := layout.tableau.leftX + 1
	wantY := layout.tableau.topY + 2
	if x != wantX || y != wantY || !visible {
		t.Fatalf("cursor = (%d, %d, %v), want (%d, %d, true)", x, y, visible, wantX, wantY)
	}
}

// TestFoundationForSuit tests FoundationForSuit.
// It accepts parameters t *testing.T.
// It returns no value.
func TestFoundationForSuit(t *testing.T) {
	tests := map[string]int{
		"S": firstFoundation,
		"H": firstFoundation + 1,
		"D": firstFoundation + 2,
		"C": firstFoundation + 3,
		"?": -1,
	}
	for suit, want := range tests {
		if got := foundationForSuit(suit); got != want {
			t.Errorf("foundationForSuit(%q) = %d, want %d", suit, got, want)
		}
	}
}

// TestNewGame tests NewGame.
// It accepts parameters t *testing.T.
// It returns no value.
func TestNewGame(t *testing.T) {
	for _, variant := range []int{1, 3} {
		g := newGame(variant)
		config := configForVariant(variant)
		if g.variant != variant || g.config != config || len(g.stacks) != pileCount {
			t.Fatalf("newGame(%d) returned invalid state: variant=%d piles=%d", variant, g.variant, len(g.stacks))
		}
		for i := 0; i < tableauCount; i++ {
			if len(g.stacks[i].Cards) != i+1 || g.stacks[i].Ptype != 'T' {
				t.Errorf("tableau %d initialized as %+v", i, g.stacks[i])
			}
		}
		if len(g.stacks[wastePile].Cards) != variant || g.stacks[wastePile].Ptype != 'W' {
			t.Errorf("waste initialized as %+v for variant %d", g.stacks[wastePile], variant)
		}
		for i := firstFoundation; i < pileCount; i++ {
			if g.stacks[i].Ptype != 'A' || len(g.stacks[i].Cards) != 0 {
				t.Errorf("foundation %d initialized as %+v", i, g.stacks[i])
			}
		}

		if g.deck.LastDealt != 28+variant {
			t.Errorf("deck dealt %d cards, want %d", g.deck.LastDealt, 28+variant)
		}
	}
}

// TestConfigForVariant tests ConfigForVariant.
// It accepts parameters t *testing.T.
// It returns no value.
func TestConfigForVariant(t *testing.T) {
	if got := configForVariant(1); got != (variantConfig{wasteSize: 1, maxPasses: 1}) {
		t.Errorf("configForVariant(1) = %+v", got)
	}
	if got := configForVariant(3); got != (variantConfig{wasteSize: 3, maxPasses: 3}) {
		t.Errorf("configForVariant(3) = %+v", got)
	}
	if got := configForVariant(2); got != (variantConfig{}) {
		t.Errorf("configForVariant(2) = %+v, want zero config", got)
	}
}

// TestNewGameWithDeckUsesDeterministicDeal tests NewGameWithDeckUsesDeterministicDeal.
// It accepts parameters t *testing.T.
// It returns no value.
func TestNewGameWithDeckUsesDeterministicDeal(t *testing.T) {
	deck := generic.NewDeck()
	g := newGameWithDeck(3, deck)

	if g.deck.LastDealt != 31 {
		t.Fatalf("deck position = %d, want 31", g.deck.LastDealt)
	}
	for i := 0; i < tableauCount; i++ {
		if got, want := len(g.stacks[i].Cards), i+1; got != want {
			t.Fatalf("tableau %d has %d cards, want %d", i, got, want)
		}
		if g.stacks[i].Firstfaceup != i {
			t.Errorf("tableau %d first face-up index = %d, want %d", i, g.stacks[i].Firstfaceup, i)
		}
		for j, card := range g.stacks[i].Cards {
			if card.Faceup != (j == i) {
				t.Errorf("tableau %d card %d face-up = %t, want %t", i, j, card.Faceup, j == i)
			}
		}
	}
	if got := g.stacks[0].Cards[0]; got.Rank != "2" || got.Suit != "H" {
		t.Errorf("first dealt card = %s%s, want 2H", got.Rank, got.Suit)
	}
	if got := g.stacks[wastePile].Cards; len(got) != 3 || !got[2].Faceup || got[0].Faceup || got[1].Faceup {
		t.Errorf("deterministic waste deal is incorrect: %+v", got)
	}
}

// TestCheckMoveRules tests CheckMoveRules.
// It accepts parameters t *testing.T.
// It returns no value.
func TestCheckMoveRules(t *testing.T) {
	tableau := func(card generic.Card) *solitaire.Pile {
		return &solitaire.Pile{Stack: generic.Stack{Cards: []generic.Card{card}}, Ptype: solitaire.Tableau}
	}
	foundation := func(cards ...generic.Card) *solitaire.Pile {
		return &solitaire.Pile{Stack: generic.Stack{Cards: cards}, Ptype: solitaire.Foundation}
	}
	queen := generic.NewCard("Q", "H", "red", 12, 8, true)
	king := generic.NewCard("K", "S", "black", 13, 16, true)
	ace := generic.NewCard("A", "H", "red", 1, 8, true)

	tests := []struct {
		name     string
		from, to *solitaire.Pile
		index    int
		want     bool
	}{
		{"alternating tableau", tableau(queen), tableau(king), 0, true},
		{"same color tableau", tableau(queen), tableau(generic.NewCard("K", "D", "red", 13, 4, true)), 0, false},
		{"king to empty tableau", tableau(king), &solitaire.Pile{Ptype: solitaire.Tableau}, 0, true},
		{"face-down source", tableau(generic.NewCard("Q", "H", "red", 12, 8, false)), tableau(king), 0, false},
		{"ace to empty foundation", tableau(ace), foundation(), 0, true},
		{"two after ace", tableau(generic.NewCard("2", "H", "red", 2, 8, true)), foundation(ace), 0, true},
		{"wrong foundation suit", tableau(generic.NewCard("2", "S", "black", 2, 16, true)), foundation(ace), 0, false},
		{"invalid index", tableau(queen), tableau(king), 2, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := checkMove(test.from, test.to, test.index); got != test.want {
				t.Errorf("checkMove() = %t, want %t", got, test.want)
			}
		})
	}
}

// TestApplyMoveRejectsInvalidMovesWithoutMutation tests ApplyMoveRejectsInvalidMovesWithoutMutation.
// It accepts parameters t *testing.T.
// It returns no value.
func TestApplyMoveRejectsInvalidMovesWithoutMutation(t *testing.T) {
	stacks := make([]solitaire.Pile, pileCount)
	stacks[0] = solitaire.Pile{
		Stack: generic.Stack{Cards: []generic.Card{generic.NewCard("2", "H", "red", 2, 8, true)}},
		Ptype: solitaire.Tableau,
	}
	stacks[1] = solitaire.Pile{
		Stack: generic.Stack{Cards: []generic.Card{generic.NewCard("K", "S", "black", 13, 16, true)}},
		Ptype: solitaire.Tableau,
	}
	if applyMove(stacks, move{from: 0, to: 1, count: 1}) {
		t.Fatal("invalid same-rank move was applied")
	}
	if len(stacks[0].Cards) != 1 || len(stacks[1].Cards) != 1 {
		t.Fatalf("invalid move mutated piles: source=%d target=%d", len(stacks[0].Cards), len(stacks[1].Cards))
	}
	if applyMove(stacks, move{from: 0, to: 0, count: 1}) {
		t.Fatal("self move was applied")
	}
}

func TestApplyMoveToFoundationUsesTopCard(t *testing.T) {
	stacks := make([]solitaire.Pile, pileCount)
	stacks[0] = solitaire.Pile{
		Stack: generic.Stack{Cards: []generic.Card{
			generic.NewCard("Q", "H", "red", 12, 8, false),
			generic.NewCard("A", "S", "black", 1, 16, true),
		}},
		Firstfaceup: 1,
		Ptype:       solitaire.Tableau,
	}
	stacks[firstFoundation] = solitaire.Pile{Ptype: solitaire.Foundation}

	if !applyMove(stacks, move{from: 0, to: firstFoundation}) {
		t.Fatal("default foundation move should use the top face-up card")
	}
	if len(stacks[0].Cards) != 1 || len(stacks[firstFoundation].Cards) != 1 {
		t.Fatalf("foundation move sizes: source=%d foundation=%d",
			len(stacks[0].Cards), len(stacks[firstFoundation].Cards))
	}
}

func TestApplyMoveRejectsMultipleCardsToFoundation(t *testing.T) {
	stacks := make([]solitaire.Pile, pileCount)
	stacks[0] = solitaire.Pile{
		Stack: generic.Stack{Cards: []generic.Card{
			generic.NewCard("A", "S", "black", 1, 16, true),
			generic.NewCard("2", "S", "black", 2, 16, true),
		}},
		Firstfaceup: 0,
		Ptype:       solitaire.Tableau,
	}
	stacks[firstFoundation] = solitaire.Pile{Ptype: solitaire.Foundation}

	if applyMove(stacks, move{from: 0, to: firstFoundation, count: 2}) {
		t.Fatal("multiple cards should not move to a foundation")
	}
	if len(stacks[0].Cards) != 2 || len(stacks[firstFoundation].Cards) != 0 {
		t.Fatal("rejected foundation move mutated piles")
	}
}

// TestGameApplyDeal tests GameApplyDeal.
// It accepts parameters t *testing.T.
// It returns no value.
func TestGameApplyDeal(t *testing.T) {
	g := newGame(3)
	initialDeckPosition := g.deck.LastDealt
	initialWasteSize := len(g.stacks[wastePile].Cards)

	g.apply(move{from: -1, to: -1, pass: 0, deal: true})

	if g.move.pass != 0 {
		t.Errorf("deal should not increment pass before deck exhaustion: got %d", g.move.pass)
	}
	if len(g.stacks[wastePile].Cards) != initialWasteSize+3 {
		t.Errorf("waste size = %d, want %d", len(g.stacks[wastePile].Cards), initialWasteSize+3)
	}
	if g.deck.LastDealt != initialDeckPosition+3 {
		t.Errorf("deck position = %d, want %d", g.deck.LastDealt, initialDeckPosition+3)
	}
	if g.move.deal {
		t.Errorf("applied deal action should be cleared")
	}
}

// TestGameApplyDealIncrementsPasses tests GameApplyDealIncrementsPasses.
// It accepts parameters t *testing.T.
// It returns no value.
func TestGameApplyDealIncrementsPasses(t *testing.T) {
	for _, variant := range []int{1, 3} {
		g := newGame(variant)
		dealsPerPass := (len(g.deck.Cards) - g.deck.LastDealt) / variant

		for pass := 0; pass < 3; pass++ {
			for deal := 0; deal < dealsPerPass; deal++ {
				g.apply(move{deal: true})
			}
			if g.move.pass != pass {
				t.Fatalf("variant %d: pass after deck exhaustion = %d, want %d", variant, g.move.pass, pass)
			}

			g.apply(move{deal: true})
			if g.move.pass != pass+1 {
				t.Fatalf("variant %d: pass after recycling deck = %d, want %d", variant, g.move.pass, pass+1)
			}
		}
	}
}

// TestDealToWasteVariantsAndPassHandling tests DealToWasteVariantsAndPassHandling.
// It accepts parameters t *testing.T.
// It returns no value.
func TestDealToWasteVariantsAndPassHandling(t *testing.T) {
	for _, variant := range []int{1, 3} {
		t.Run(fmt.Sprintf("variant-%d", variant), func(t *testing.T) {
			deck := generic.NewDeck()
			stacks := make([]solitaire.Pile, pileCount)
			stacks[wastePile].Ptype = solitaire.Waste
			stacks[wastePile].Cards = deck.Deal(variant, 1)
			stacks[wastePile].Firstfaceup = variant - 1
			pass := 0
			for !deck.AllDealt {
				pass = dealToWasteVariant(stacks, &deck, pass, variant)
			}
			if !deck.AllDealt {
				t.Fatal("expected deck to be exhausted")
			}
			pass = dealToWasteVariant(stacks, &deck, pass, variant)
			if pass != 1 || len(stacks[wastePile].Cards) != variant {
				t.Fatalf("recycle = pass %d, waste %d cards; want pass 1 and %d cards", pass, len(stacks[wastePile].Cards), variant)
			}
			if stacks[wastePile].Firstfaceup != variant-1 || !stacks[wastePile].Cards[variant-1].Faceup {
				t.Fatalf("new waste cards not exposed: first=%d cards=%+v", stacks[wastePile].Firstfaceup, stacks[wastePile].Cards)
			}
		})
	}
}

// TestGameHandleKeyMove tests GameHandleKeyMove.
// It accepts parameters t *testing.T.
// It returns no value.
func TestGameHandleKeyMove(t *testing.T) {
	g := &game{
		variant: 3,
		stacks:  make([]solitaire.Pile, pileCount),
		move:    move{from: -1, to: -1},
	}
	g.stacks[0].Ptype = solitaire.Tableau
	g.stacks[0].Cards = []generic.Card{
		generic.NewCard("Q", "H", "red", 12, 8, true),
	}
	g.stacks[1].Ptype = solitaire.Tableau
	g.stacks[1].Cards = []generic.Card{
		generic.NewCard("K", "S", "black", 13, 16, true),
	}

	g.handleKey(tcell.NewEventKey(tcell.KeyRune, 'A', tcell.ModNone))
	g.handleKey(tcell.NewEventKey(tcell.KeyRune, 'B', tcell.ModNone))

	if len(g.stacks[0].Cards) != 0 || len(g.stacks[1].Cards) != 2 {
		t.Errorf("move did not apply: source=%d target=%d", len(g.stacks[0].Cards), len(g.stacks[1].Cards))
	}
	if g.move.from != -1 || g.move.to != -1 {
		t.Errorf("move selection was not cleared: %+v", g.move)
	}
}

// TestGameMoveAllToFoundations tests GameMoveAllToFoundations.
// It accepts parameters t *testing.T.
// It returns no value.
func TestGameMoveAllToFoundations(t *testing.T) {
	g := &game{
		stacks: make([]solitaire.Pile, pileCount),
		move:   move{from: -1, to: -1},
	}
	for i := firstFoundation; i < pileCount; i++ {
		g.stacks[i].Ptype = solitaire.Foundation
	}
	g.stacks[0] = solitaire.Pile{
		Stack: generic.Stack{Cards: []generic.Card{
			generic.NewCard("4", "S", "black", 4, 16, false),
			generic.NewCard("A", "S", "black", 1, 16, true),
		}},
		Firstfaceup: 1,
		Ptype:       solitaire.Tableau,
	}
	g.stacks[1] = solitaire.Pile{
		Stack:       generic.Stack{Cards: []generic.Card{generic.NewCard("2", "S", "black", 2, 16, true)}},
		Firstfaceup: 0,
		Ptype:       solitaire.Tableau,
	}
	g.stacks[wastePile] = solitaire.Pile{
		Stack:       generic.Stack{Cards: []generic.Card{generic.NewCard("A", "H", "red", 1, 8, true)}},
		Firstfaceup: 0,
		Ptype:       solitaire.Waste,
	}

	g.moveAllToFoundations()

	if len(g.stacks[firstFoundation].Cards) != 2 {
		t.Fatalf("spades foundation has %d cards, want 2", len(g.stacks[firstFoundation].Cards))
	}
	if len(g.stacks[0].Cards) != 1 || !g.stacks[0].Cards[0].Faceup {
		t.Fatal("moving the visible ace should reveal the next tableau card")
	}
	if len(g.stacks[firstFoundation+1].Cards) != 1 {
		t.Fatalf("hearts foundation has %d cards, want 1", len(g.stacks[firstFoundation+1].Cards))
	}
}

// TestGameApplyAutoFoundationAndWinCount tests GameApplyAutoFoundationAndWinCount.
// It accepts parameters t *testing.T.
// It returns no value.
func TestGameApplyAutoFoundationAndWinCount(t *testing.T) {
	g := &game{stacks: make([]solitaire.Pile, pileCount), move: move{from: -1, to: -1}}
	for i := firstFoundation; i < pileCount; i++ {
		g.stacks[i].Ptype = solitaire.Foundation
	}
	g.stacks[0] = solitaire.Pile{
		Stack:       generic.Stack{Cards: []generic.Card{generic.NewCard("A", "S", "black", 1, 16, true)}},
		Firstfaceup: 0,
		Ptype:       solitaire.Tableau,
	}
	g.stacks[1] = solitaire.Pile{
		Stack:       generic.Stack{Cards: []generic.Card{generic.NewCard("2", "S", "black", 2, 16, true)}},
		Firstfaceup: 0,
		Ptype:       solitaire.Tableau,
	}
	g.stacks[wastePile] = solitaire.Pile{
		Stack:       generic.Stack{Cards: []generic.Card{generic.NewCard("A", "H", "red", 1, 8, true)}},
		Firstfaceup: 0,
		Ptype:       solitaire.Waste,
	}
	if !g.apply(move{autoFoundation: true}) {
		t.Fatal("auto-foundation action was not acknowledged")
	}
	if len(g.stacks[firstFoundation].Cards) != 2 || len(g.stacks[firstFoundation+1].Cards) != 1 {
		t.Fatalf("foundations after auto-move: spades=%d hearts=%d", len(g.stacks[firstFoundation].Cards), len(g.stacks[firstFoundation+1].Cards))
	}
	if len(g.stacks[0].Cards) != 0 || len(g.stacks[1].Cards) != 0 {
		t.Fatalf("tableau still has cards after auto-foundation: %d, %d", len(g.stacks[0].Cards), len(g.stacks[1].Cards))
	}
}

// TestGameWon tests GameWon.
// It accepts parameters t *testing.T.
// It returns no value.
func TestGameWon(t *testing.T) {
	g := &game{stacks: make([]solitaire.Pile, pileCount)}
	for i := firstFoundation; i < pileCount; i++ {
		g.stacks[i].Ptype = solitaire.Foundation
		g.stacks[i].Cards = make([]generic.Card, 13)
	}
	if !gameWon(g) {
		t.Fatal("four complete foundations should be a win")
	}
	g.stacks[firstFoundation].Cards = g.stacks[firstFoundation].Cards[:12]
	if gameWon(g) {
		t.Fatal("incomplete foundations should not be a win")
	}
}

// TestDealToWaste tests DealToWaste.
// It accepts parameters t *testing.T.
// It returns no value.
func TestDealToWaste(t *testing.T) {
	deck := generic.NewDeck()
	stacks := make([]solitaire.Pile, pileCount)
	stacks[wastePile].Cards = deck.Deal(3, 1)
	stacks[wastePile].Firstfaceup = len(stacks[wastePile].Cards) - 1
	pass := dealToWasteVariant(stacks, &deck, 0, 3)
	if len(stacks[wastePile].Cards) != 6 {
		t.Errorf("Should have 6 cards on stack but have %d", len(stacks[wastePile].Cards))
	}
	if pass != 0 {
		t.Errorf("Pass should be 0 but was %d", pass)
	}
	deck.AllDealt = true
	pass = dealToWasteVariant(stacks, &deck, 0, 3)
	if len(stacks[wastePile].Cards) != 3 {
		t.Errorf("Should have 3 cards on stack but have %d", len(stacks[wastePile].Cards))
	}
	if pass != 1 {
		t.Errorf("Pass should be 1 but was %d", pass)
	}
	if len(deck.Cards) != 6 {
		t.Errorf("deck should have 6 cards left but has %d", len(deck.Cards))
	}
}

// TestProcessKey tests ProcessKey.
// It accepts parameters t *testing.T.
// It returns no value.
func TestProcessKey(t *testing.T) {
	stacks := make([]solitaire.Pile, pileCount)
	stacks[0].Cards = append(stacks[0].Cards, generic.NewCard("Q", "S", "black", 12, 16, true))
	stacks[0].Ptype = solitaire.Tableau
	stacks[1].Cards = append(stacks[1].Cards, generic.NewCard("4", "S", "black", 4, 16, true))
	stacks[1].Ptype = solitaire.Tableau
	stacks[2].Cards = append(stacks[2].Cards, generic.NewCard("T", "S", "black", 10, 16, true))
	stacks[2].Ptype = solitaire.Tableau
	stacks[3].Cards = append(stacks[3].Cards, generic.NewCard("8", "S", "black", 8, 16, true))
	stacks[3].Ptype = solitaire.Tableau
	stacks[4].Cards = append(stacks[4].Cards, generic.NewCard("9", "S", "black", 9, 16, true))
	stacks[4].Ptype = solitaire.Tableau
	stacks[5].Cards = append(stacks[5].Cards, generic.NewCard("7", "S", "black", 7, 16, true))
	stacks[5].Ptype = solitaire.Tableau
	stacks[6].Cards = append(stacks[6].Cards, generic.NewCard("3", "D", "red", 3, 4, true))
	stacks[6].Ptype = solitaire.Tableau
	cm := move{from: -1, to: -1, pass: 0, count: 0}
	cm = parseKey(tcell.NewEventKey(tcell.KeyRune, 'O', tcell.ModNone), stacks, cm)
	if cm.to != -1 || cm.from != -1 || cm.pass != 0 {
		t.Errorf("Expected -1, -1, 0 but was %d, %d, %d", cm.to, cm.from, cm.pass)
	}
	cm = move{from: -1, to: -1, pass: 0, count: 0}
	cm = parseKey(tcell.NewEventKey(tcell.KeyRune, 'Q', tcell.ModNone), stacks, cm)
	if cm.to != -1 || cm.from != -1 || cm.pass != 3 {
		t.Errorf("Expected -1, -1, 3 but was %d, %d, %d", cm.to, cm.from, cm.pass)
	}
	cm = parseKey(tcell.NewEventKey(tcell.KeyRune, 'M', tcell.ModNone), stacks, cm)
	if !cm.autoFoundation || cm.from != -1 || cm.to != -1 {
		t.Errorf("Expected auto-foundation action but was %v", cm)
	}
	cm = move{from: -1, to: -1, pass: 0, count: 0}
	cm = parseKey(tcell.NewEventKey(tcell.KeyRune, ' ', tcell.ModNone), stacks, cm)
	if cm.to != -1 || cm.from != -1 || cm.pass != 0 || !cm.deal {
		t.Errorf("Expected -1, -1, 0, deal=true but was %d, %d, %d, deal=%t", cm.to, cm.from, cm.pass, cm.deal)
	}
	if len(stacks[wastePile].Cards) != 0 {
		t.Errorf("key parsing should not mutate the waste pile")
	}
	cm = move{from: -1, to: -1, pass: 0, count: 0}
	cm = parseKey(tcell.NewEventKey(tcell.KeyRune, 'B', tcell.ModNone), stacks, cm)
	if cm.to != -1 || cm.from != 1 || cm.pass != 0 {
		t.Errorf("Expected -1, 1, 0 but was %v", cm)
	}
	cm = move{from: 1, to: -1, pass: 0, count: 0}
	cm = parseKey(tcell.NewEventKey(tcell.KeyRune, 'F', tcell.ModNone), stacks, cm)
	if cm.to != 5 || cm.from != 1 || cm.pass != 0 {
		t.Errorf("Expected 5, 1, 0 but was %d, %d, %d", cm.to, cm.from, cm.pass)
	}
	cm = parseKey(tcell.NewEventKey(tcell.KeyRune, '1', tcell.ModNone), stacks, cm)
	cm = parseKey(tcell.NewEventKey(tcell.KeyRune, '2', tcell.ModNone), stacks, cm)
	if cm.to != -1 || cm.from != -1 || cm.pass != 0 || cm.count != 12 {
		t.Errorf("Expected -1, -1, 0, 12 but was %v", cm)
	}
	cm = move{from: -1, to: -1, pass: 0, count: 0}
	cm = parseKey(tcell.NewEventKey(tcell.KeyRune, 'W', tcell.ModNone), stacks, cm)
	if cm.to != -1 || cm.from != 7 || cm.pass != 0 {
		t.Errorf("Expected -1, 7, 0 but was %d, %d, %d", cm.to, cm.from, cm.pass)
	}
	cm = move{from: 1, to: -1, pass: 0, count: 0}
	cm = parseKey(tcell.NewEventKey(tcell.KeyEnter, ' ', tcell.ModNone), stacks, cm)
	if cm.to != 8 || cm.from != 1 || cm.pass != 0 {
		t.Errorf("Expected 8, 1, 0 but was %d, %d, %d", cm.to, cm.from, cm.pass)
	}
	cm = move{from: 6, to: -1, pass: 0, count: 0}
	cm = parseKey(tcell.NewEventKey(tcell.KeyEnter, ' ', tcell.ModNone), stacks, cm)
	if cm.to != 10 || cm.from != 6 || cm.pass != 0 {
		t.Errorf("Expected 10, 6, 0 but was %d, %d, %d", cm.to, cm.from, cm.pass)
	}
	stacks[6].Cards[0].Suit = "H"
	cm = parseKey(tcell.NewEventKey(tcell.KeyEnter, ' ', tcell.ModNone), stacks, cm)
	if cm.to != 9 || cm.from != 6 || cm.pass != 0 {
		t.Errorf("Expected 9, 6, 0 but was %d, %d, %d", cm.to, cm.from, cm.pass)
	}
	stacks[6].Cards[0].Suit = "C"
	cm = parseKey(tcell.NewEventKey(tcell.KeyEnter, ' ', tcell.ModNone), stacks, cm)
	if cm.to != 11 || cm.from != 6 || cm.pass != 0 {
		t.Errorf("Expected 11, 6, 0 but was %d, %d, %d", cm.to, cm.from, cm.pass)
	}
}

// TestMoveCards tests MoveCards.
// It accepts parameters t *testing.T.
// It returns no value.
func TestMoveCards(t *testing.T) {
	var cm2 move
	stacks := make([]solitaire.Pile, 12)
	stacks[0].Cards = append(stacks[0].Cards, generic.NewCard("Q", "S", "black", 12, 16, true))
	stacks[0].Ptype = solitaire.Tableau
	stacks[1].Cards = append(stacks[1].Cards, generic.NewCard("4", "S", "black", 4, 16, true))
	stacks[1].Ptype = solitaire.Tableau
	stacks[2].Cards = append(stacks[2].Cards, generic.NewCard("T", "S", "black", 10, 16, true))
	stacks[2].Ptype = solitaire.Tableau
	stacks[3].Cards = append(stacks[3].Cards, generic.NewCard("8", "S", "black", 8, 16, true))
	stacks[3].Ptype = solitaire.Tableau
	stacks[4].Cards = append(stacks[4].Cards, generic.NewCard("9", "S", "black", 9, 16, true))
	stacks[4].Ptype = solitaire.Tableau
	stacks[5].Cards = append(stacks[5].Cards, generic.NewCard("7", "S", "black", 7, 16, true))
	stacks[5].Ptype = solitaire.Tableau
	stacks[6].Cards = append(stacks[6].Cards, generic.NewCard("3", "D", "red", 3, 4, true))
	stacks[6].Ptype = solitaire.Tableau
	cm := move{from: -1, to: -1, pass: 0, count: 0}
	cm2 = moveCards(stacks[:], cm)
	if cm2 != cm {
		t.Errorf("Expected %v but was %v", cm, cm2)
	}

	cm = move{from: 1, to: -1, pass: 0, count: 0}
	cm2 = moveCards(stacks[:], cm)
	if cm2 != cm {
		t.Errorf("Expected %v but was %v", cm, cm2)
	}
	cm = move{from: 1, to: 1, pass: 0, count: 0}
	cm2 = moveCards(stacks[:], cm)
	if cm2.from != -1 || cm2.to != -1 {
		t.Errorf("Expected -1, -1 but was %d, %d", cm2.from, cm2.to)
	}
	cm = move{from: 4, to: 5, pass: 0, count: 0}
	cm2 = moveCards(stacks[:], cm)
	if cm2.from != -1 || cm2.to != -1 || len(stacks[4].Cards) != 1 || len(stacks[5].Cards) != 1 {
		t.Errorf("Expected -1, -1, 1, 1 but was %d, %d, %d, %d", cm2.from, cm2.to, len(stacks[4].Cards), len(stacks[5].Cards))
	}
	cm = move{from: 6, to: 1, pass: 0, count: 0}
	cm2 = moveCards(stacks[:], cm)
	if cm2.from != -1 || cm2.to != -1 || len(stacks[1].Cards) != 2 || len(stacks[6].Cards) != 0 {
		t.Errorf("Expected -1, -1, 2, 0 but was %d, %d, %d, %d", cm2.from, cm2.to, len(stacks[1].Cards), len(stacks[6].Cards))
	}
	stacks[6].Cards = append(stacks[6].Cards, generic.NewCard("J", "D", "red", 11, 4, false))
	stacks[6].Cards = append(stacks[6].Cards, generic.NewCard("9", "C", "black", 9, 2, false))
	stacks[6].Cards = append(stacks[6].Cards, generic.NewCard("7", "C", "black", 7, 2, true))
	stacks[6].Cards = append(stacks[6].Cards, generic.NewCard("6", "D", "red", 6, 4, true))
	stacks[6].Cards = append(stacks[6].Cards, generic.NewCard("5", "S", "black", 5, 16, true))
	cm = move{from: 6, to: 5, pass: 0, count: 2}
	cm2 = moveCards(stacks[:], cm)
	if cm2.from != -1 || cm2.to != -1 || len(stacks[5].Cards) != 3 || len(stacks[6].Cards) != 3 {
		t.Errorf("Expected -1, -1, 3, 3 but was %d, %d, %d, %d", cm2.from, cm2.to, len(stacks[5].Cards), len(stacks[6].Cards))
	}
	if !stacks[6].Cards[len(stacks[6].Cards)-1].Faceup {
		t.Errorf("expected last card to be faceup but it was not")
	}
	stacks[4].Cards = append(stacks[4].Cards, generic.NewCard("8", "D", "red", 8, 4, true))
	stacks[4].Firstfaceup = len(stacks[4].Cards) - 1
	stacks[6].Firstfaceup = len(stacks[6].Cards) - 1
	cm = move{from: 6, to: 4, pass: 0, count: 1}
	cm2 = moveCards(stacks[:], cm)
	if cm2.from != -1 || cm2.to != -1 || len(stacks[4].Cards) != 3 || len(stacks[6].Cards) != 2 {
		t.Errorf("Expected -1, -1, 3, 2 but was %d, %d, %d, %d", cm2.from, cm2.to, len(stacks[4].Cards), len(stacks[6].Cards))
	}
}

// screenText performs the screen text operation.
// It accepts parameters s tcell.SimulationScreen.
// It returns string.
func screenText(s tcell.SimulationScreen) string {
	contents, _, _ := s.GetContents()
	var text strings.Builder
	for _, cell := range contents {
		text.WriteString(string(cell.Runes))
	}
	return text.String()
}

// TestFocusOrderAndMoveFocus tests FocusOrderAndMoveFocus.
// It accepts parameters t *testing.T.
// It returns no value.
func TestFocusOrderAndMoveFocus(t *testing.T) {
	want := []int{wastePile, firstFoundation, firstFoundation + 1, firstFoundation + 2, firstFoundation + 3, 0, 1, 2, 3, 4, 5, 6}
	if got := focusOrder(); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("focusOrder() = %v, want %v", got, want)
	}
	ui := newUIState()
	ui.focus = wastePile
	ui.moveFocus(-1)
	if ui.focus != 6 || !strings.Contains(ui.message, "Tableau 7") {
		t.Fatalf("backward focus = %+v", ui)
	}
	ui.moveFocus(1)
	if ui.focus != wastePile || !strings.Contains(ui.message, "Waste") {
		t.Fatalf("wrapped focus = %+v", ui)
	}
}

// TestHandleUIKeyNavigationAndCommands tests HandleUIKeyNavigationAndCommands.
// It accepts parameters t *testing.T.
// It returns no value.
func TestHandleUIKeyNavigationAndCommands(t *testing.T) {
	g := newGameWithDeck(1, generic.NewDeck())
	ui := newUIState()
	ui.focus = wastePile
	keys := []tcell.EventKey{
		*tcell.NewEventKey(tcell.KeyRight, 0, tcell.ModNone),
		*tcell.NewEventKey(tcell.KeyDown, 0, tcell.ModNone),
		*tcell.NewEventKey(tcell.KeyRune, 'h', tcell.ModNone),
		*tcell.NewEventKey(tcell.KeyRune, 'l', tcell.ModNone),
		*tcell.NewEventKey(tcell.KeyRune, 'k', tcell.ModNone),
	}
	for i := range keys {
		handleUIKey(&keys[i], g, &ui)
	}
	if ui.focus != firstFoundation {
		t.Fatalf("navigation ended at %d, want %d", ui.focus, firstFoundation)
	}
	ui.focus = 0
	handleUIKey(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), g, &ui)
	if ui.selected != 0 {
		t.Fatalf("enter did not select tableau: %+v", ui)
	}
	handleUIKey(tcell.NewEventKey(tcell.KeyRune, '2', tcell.ModNone), g, &ui)
	if ui.count != 2 {
		t.Fatalf("count = %d, want 2", ui.count)
	}
	handleUIKey(tcell.NewEventKey(tcell.KeyEscape, 0, tcell.ModNone), g, &ui)
	if ui.selected != -1 || ui.count != 0 {
		t.Fatalf("escape did not clear selection: %+v", ui)
	}
	ui.focus = firstFoundation
	handleUIKey(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), g, &ui)
	if !strings.Contains(ui.message, "cannot be selected") {
		t.Fatalf("empty foundation message = %q", ui.message)
	}
	handleUIKey(tcell.NewEventKey(tcell.KeyRune, 'N', tcell.ModNone), g, &ui)
	if !ui.restart {
		t.Fatal("N did not request restart")
	}
	handleUIKey(tcell.NewEventKey(tcell.KeyRune, 'Q', tcell.ModNone), g, &ui)
	handleUIKey(tcell.NewEventKey(tcell.KeyRune, 'x', tcell.ModNone), g, &ui)
	if ui.confirm || ui.quit {
		t.Fatalf("invalid confirmation response = %+v", ui)
	}
	handleUIKey(tcell.NewEventKey(tcell.KeyRune, 'Q', tcell.ModNone), g, &ui)
	handleUIKey(tcell.NewEventKey(tcell.KeyRune, 'Q', tcell.ModNone), g, &ui)
	if !ui.quit {
		t.Fatal("second Q did not confirm quit")
	}
}

// TestHandleUIKeyRuneDestinationsAndHelp tests HandleUIKeyRuneDestinationsAndHelp.
// It accepts parameters t *testing.T.
// It returns no value.
func TestHandleUIKeyRuneDestinationsAndHelp(t *testing.T) {
	g := &game{stacks: make([]solitaire.Pile, pileCount), move: move{from: -1, to: -1}}
	g.stacks[0] = solitaire.Pile{Stack: generic.Stack{Cards: []generic.Card{generic.NewCard("Q", "H", "red", 12, 8, true)}}, Ptype: solitaire.Tableau}
	g.stacks[1] = solitaire.Pile{Stack: generic.Stack{Cards: []generic.Card{generic.NewCard("K", "S", "black", 13, 16, true)}}, Ptype: solitaire.Tableau}
	ui := newUIState()
	ui.focus = 0
	handleUIKey(tcell.NewEventKey(tcell.KeyEnter, 0, tcell.ModNone), g, &ui)
	handleUIKey(tcell.NewEventKey(tcell.KeyRune, 'B', tcell.ModNone), g, &ui)
	if len(g.stacks[0].Cards) != 0 || len(g.stacks[1].Cards) != 2 {
		t.Fatalf("rune destination did not move cards: %+v", g.stacks)
	}
	handleUIKey(tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone), g, &ui)
	if !ui.help {
		t.Fatal("help did not open")
	}
	handleUIKey(tcell.NewEventKey(tcell.KeyRune, '?', tcell.ModNone), g, &ui)
	if ui.help {
		t.Fatal("help did not close")
	}
}

// TestRenderingBranches tests RenderingBranches.
// It accepts parameters t *testing.T.
// It returns no value.
func TestRenderingBranches(t *testing.T) {
	s := mkTestScreen(t, "")
	defer s.Fini()
	s.SetSize(80, 25)
	layout, err := drawScreen(s, tcell.StyleDefault, 1)
	if err != nil {
		t.Fatal(err)
	}
	g := &game{stacks: make([]solitaire.Pile, pileCount), deck: generic.Deck{Cards: make([]generic.Card, 52)}}
	for i := 0; i < tableauCount; i++ {
		g.stacks[i].Ptype = solitaire.Tableau
	}
	g.stacks[wastePile].Ptype = solitaire.Waste
	for i := firstFoundation; i < pileCount; i++ {
		g.stacks[i].Ptype = solitaire.Foundation
	}
	g.stacks[0].Cards = []generic.Card{generic.NewCard("K", "S", "black", 13, 16, false), generic.NewCard("Q", "H", "red", 12, 8, true)}
	g.stacks[0].Firstfaceup = 1
	g.stacks[wastePile].Cards = []generic.Card{generic.NewCard("A", "C", "black", 1, 2, true)}
	g.stacks[wastePile].Firstfaceup = 0
	g.stacks[firstFoundation].Cards = []generic.Card{generic.NewCard("A", "S", "black", 1, 16, true)}
	ui := newUIState()
	ui.focus = wastePile
	ui.selected = 0
	showStacks(s, g.stacks, layout, tcell.StyleDefault, ui)
	renderStatus(s, g, ui, tcell.StyleDefault)
	s.Show()
	if text := screenText(s); !strings.Contains(text, "##") || !strings.Contains(text, "*") || !strings.Contains(text, "FOCUS: Waste") {
		t.Fatalf("rendered branches missing: %q", text)
	}
	ui.help = true
	renderStatus(s, g, ui, tcell.StyleDefault)
	s.Show()
	if !strings.Contains(screenText(s), "HELP:") {
		t.Fatal("help status missing")
	}
	renderTooSmall(s, tcell.StyleDefault, errors.New("too small"))
	if !strings.Contains(screenText(s), "too small") {
		t.Fatal("small-screen message missing")
	}
}

// TestCheckMoveAndApplyMoveEdges tests CheckMoveAndApplyMoveEdges.
// It accepts parameters t *testing.T.
// It returns no value.
func TestCheckMoveAndApplyMoveEdges(t *testing.T) {
	if checkMove(nil, nil, 0) || checkMove(&solitaire.Pile{}, &solitaire.Pile{}, 0) {
		t.Fatal("nil/empty move accepted")
	}
	source := &solitaire.Pile{Stack: generic.Stack{Cards: []generic.Card{generic.NewCard("A", "S", "black", 1, 16, true)}}, Ptype: solitaire.Foundation}
	target := &solitaire.Pile{Ptype: solitaire.Tableau}
	if checkMove(source, target, 0) {
		t.Fatal("foundation source accepted")
	}
	stacks := make([]solitaire.Pile, pileCount)
	stacks[0] = solitaire.Pile{Stack: generic.Stack{Cards: []generic.Card{generic.NewCard("A", "S", "black", 1, 16, true)}}, Ptype: solitaire.Tableau}
	stacks[firstFoundation] = solitaire.Pile{Ptype: solitaire.Foundation}
	for _, cm := range []move{{from: -1, to: 0, count: 1}, {from: 0, to: -1, count: 1}, {from: 99, to: 0, count: 1}, {from: 0, to: firstFoundation, count: 2}} {
		if applyMove(stacks, cm) {
			t.Fatalf("invalid applyMove accepted: %+v", cm)
		}
	}
}

// TestApplyAndFoundationNoopEdges tests ApplyAndFoundationNoopEdges.
// It accepts parameters t *testing.T.
// It returns no value.
func TestApplyAndFoundationNoopEdges(t *testing.T) {
	g := &game{stacks: make([]solitaire.Pile, pileCount), move: move{from: -1, to: -1}}
	if g.apply(move{}) {
		t.Fatal("empty action reported applied")
	}
	g.moveAllToFoundations()
	if gameWon(g) {
		t.Fatal("empty game reported won")
	}
	g.stacks[firstFoundation].Ptype = solitaire.Foundation
	g.stacks[firstFoundation].Cards = make([]generic.Card, 51)
	if gameWon(g) {
		t.Fatal("one oversized foundation reported won")
	}
}
