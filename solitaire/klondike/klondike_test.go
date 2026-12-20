// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"testing"

	"github.com/gdamore/tcell"
	"github.com/tmasterson/cardgames/generic"
	"github.com/tmasterson/cardgames/solitaire"
)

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
}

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
