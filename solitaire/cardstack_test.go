// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
package solitaire

import (
	"testing"

	"github.com/tmasterson/cardgames/generic"
)

// CheckMove checks whether move is valid.
// It accepts parameters to *Pile, index int.
// It returns bool.
func (p *Pile) CheckMove(to *Pile, index int) bool {
	if to == nil || index < 0 || index >= len(p.Cards) || len(p.Cards) == 0 || p.Ptype == Foundation {
		return false
	}
	card1 := p.Cards[index]
	var card2 generic.Card
	if len(to.Cards) > 0 {
		card2 = to.Cards[len(to.Cards)-1]
	}
	switch to.Ptype {
	case Tableau:
		return (card1.Rvalue == card2.Rvalue-1 && card1.Color != card2.Color && card1.Faceup && card2.Faceup) ||
			(card1.Rvalue == 13 && card2.Rvalue == 0 && card1.Faceup)
	case Foundation:
		return (card1.Rvalue == 1 && card2.Rvalue == 0) ||
			(card1.Rvalue-1 == card2.Rvalue && card1.Suit == card2.Suit)
	default:
		return false
	}
}

// TestAdd tests Add.
// It accepts parameters t *testing.T.
// It returns no value.
func TestAdd(t *testing.T) {
	var p1 Pile
	c1 := make([]generic.Card, 3)
	c2 := make([]generic.Card, 2)
	c1[0] = generic.NewCard("K", "S", "black", 13, 16, false)
	c1[1] = generic.NewCard("Q", "S", "black", 12, 16, false)
	c1[2] = generic.NewCard("K", "D", "Red", 13, 8, true)
	p1.Add(c1)
	if len(p1.Cards) != 3 {
		t.Errorf("Expected 3 but was %d.", len(p1.Cards))
	}
	if p1.Cards[0] != c1[0] {
		t.Errorf("Expected %+v, but got %+v.", c1[0], p1.Cards[0])
	}
	if p1.Cards[1] != c1[1] {
		t.Errorf("Expected %+v, but got %+v.", c1[1], p1.Cards[1])
	}
	if p1.Cards[2] != c1[2] {
		t.Errorf("Expected %+v, but got %+v.", c1[2], p1.Cards[2])
	}
	c2[0] = generic.NewCard("Q", "C", "black", 12, 2, true)
	c2[1] = generic.NewCard("J", "H", "red", 11, 8, true)
	p1.Add(c2)
	if len(p1.Cards) != 5 {
		t.Errorf("Expected 5 but was %d.", len(p1.Cards))
	}
	if p1.Cards[3] != c2[0] {
		t.Errorf("Expected %+v, but got %+v.", c2[0], p1.Cards[3])
	}
	if p1.Cards[4] != c2[1] {
		t.Errorf("Expected %+v, but got %+v.", c2[1], p1.Cards[4])
	}
}

// TestReduce tests Reduce.
// It accepts parameters t *testing.T.
// It returns no value.
func TestReduce(t *testing.T) {
	var p1 Pile
	c1 := make([]generic.Card, 5)
	c1[0] = generic.NewCard("K", "S", "black", 13, 16, false)
	c1[1] = generic.NewCard("Q", "S", "black", 12, 16, false)
	c1[2] = generic.NewCard("K", "D", "Red", 13, 8, true)
	c1[3] = generic.NewCard("Q", "C", "black", 12, 2, true)
	c1[4] = generic.NewCard("J", "H", "red", 11, 8, true)
	p1.Cards = c1
	p1.Reduce(3)
	if len(p1.Cards) != 3 {
		t.Errorf("Expected 3 but was %d.", len(p1.Cards))
	}
	if p1.Cards[0] != c1[0] {
		t.Errorf("Expected %+v, but got %+v.", c1[0], p1.Cards[0])
	}
	if p1.Cards[1] != c1[1] {
		t.Errorf("Expected %+v, but got %+v.", c1[1], p1.Cards[1])
	}
	if p1.Cards[2] != c1[2] {
		t.Errorf("Expected %+v, but got %+v.", c1[2], p1.Cards[2])
	}
}

// TestChangeFirstFaceUp tests ChangeFirstFaceUp.
// It accepts parameters t *testing.T.
// It returns no value.
func TestChangeFirstFaceUp(t *testing.T) {
	var p1 Pile
	p1.ChangeFirstFaceUp()
	if p1.Firstfaceup != 0 {
		t.Errorf("expected 0 but got %d", p1.Firstfaceup)
	}
	c1 := generic.NewCard("K", "S", "black", 13, 16, false)
	p1.Cards = append(p1.Cards, c1)
	c1 = generic.NewCard("Q", "S", "black", 12, 16, false)
	p1.Cards = append(p1.Cards, c1)
	c1 = generic.NewCard("K", "D", "Red", 13, 8, false)
	p1.Cards = append(p1.Cards, c1)
	c1 = generic.NewCard("Q", "C", "black", 12, 2, false)
	p1.Cards = append(p1.Cards, c1)
	p1.Firstfaceup = 4
	p1.ChangeFirstFaceUp()
	if p1.Firstfaceup != 3 {
		t.Errorf("expected 3 but was %d", p1.Firstfaceup)
	}
	if !p1.Cards[3].Faceup {
		t.Errorf("expected true but was false")
	}
	p1.Firstfaceup = 0
	p1.ChangeFirstFaceUp()
	if !p1.Cards[0].Faceup {
		t.Errorf("expected true but was false")
	}
	if p1.Firstfaceup != 0 {
		t.Errorf("expected 0 but was %d", p1.Firstfaceup)
	}
}

// TestCheckMove tests CheckMove.
// It accepts parameters t *testing.T.
// It returns no value.
func TestCheckMove(t *testing.T) {
	var p1, p2 Pile
	if p1.CheckMove(&p2, 0) {
		t.Errorf("expected false but was true")
	}
	p1.Cards = append(p1.Cards, generic.NewCard("K", "S", "black", 13, 16, true))
	if p1.CheckMove(&p2, -1) || p1.CheckMove(&p2, 1) {
		t.Errorf("out-of-range move indexes should be rejected")
	}
	p1.Cards = p1.Cards[:0]
	p1.Cards = append(p1.Cards, generic.NewCard("K", "S", "black", 13, 16, false))
	p1.Cards = append(p1.Cards, generic.NewCard("j", "S", "black", 11, 16, true))
	p2.Cards = append(p2.Cards, generic.NewCard("t", "H", "red", 10, 8, true))
	p1.Ptype = 'T'
	p2.Ptype = 'A'
	if p2.CheckMove(&p1, 0) {
		t.Errorf("expected false but was true")
	}
	p1.Cards[0].Faceup = true
	if p1.CheckMove(&p2, 0) {
		t.Errorf("Can not move a king at the bottom of a pile")
	}
	p1.Cards = p1.Cards[:0]
	p2.Cards = p2.Cards[:0]
	p1.Cards = append(p1.Cards, generic.NewCard("K", "S", "black", 13, 16, true))
	p2.Cards = append(p2.Cards, generic.NewCard("Q", "S", "black", 12, 16, true))
	if !p1.CheckMove(&p2, 0) {
		t.Errorf("Expected true moving %v %c, to %v %c", p1.Cards, p1.Ptype, p2.Cards, p2.Ptype)
	}
	p1.Cards = p1.Cards[:0]
	p2.Cards = p2.Cards[:0]
	p1.Cards = append(p1.Cards, generic.NewCard("K", "S", "black", 13, 16, true))
	p1.Cards = append(p1.Cards, generic.NewCard("j", "S", "black", 11, 16, true))
	p2.Cards = append(p2.Cards, generic.NewCard("t", "H", "red", 10, 8, true))
	p1.Ptype = 'T'
	p2.Ptype = 'T'
	if !p2.CheckMove(&p1, 0) {
		t.Errorf("Should have gotten true for move of %+v to %+v", p2.Cards[0], p1.Cards[len(p1.Cards)-1])
	}
	p1.Cards = p1.Cards[:0]
	p2.Cards = append(p2.Cards, generic.NewCard("K", "C", "black", 13, 2, true))
	if !p2.CheckMove(&p1, 1) {
		t.Errorf("SHould have been able to move %+v to %+v", p2.Cards, p1.Cards)
	}
	p1.Ptype = 'A'
	p2.Cards = append(p2.Cards, generic.NewCard("A", "C", "black", 1, 2, true))
	if !p2.CheckMove(&p1, 2) {
		t.Errorf("SHould have been able to move %+v to %+v", p2.Cards[2], p1.Cards)
	}
	p2.Ptype = 'A'
	p1.Ptype = 'T'
	p1.Cards = append(p1.Cards, generic.NewCard("2", "C", "black", 2, 2, true))
	if !p1.CheckMove(&p2, 0) {
		t.Errorf("SHould have been able to move %+v to %+v", p1.Cards[0], p2.Cards[2])
	}
}

// TestDoMove tests DoMove.
// It accepts parameters t *testing.T.
// It returns no value.
func TestDoMove(t *testing.T) {
	var p1, p2 Pile
	p1.Cards = append(p1.Cards, generic.NewCard("j", "S", "black", 11, 16, true))
	p2.Cards = append(p2.Cards, generic.NewCard("t", "H", "red", 10, 8, true))
	p2.Cards = append(p2.Cards, generic.NewCard("9", "S", "black", 9, 16, true))
	p2.Cards = append(p2.Cards, generic.NewCard("8", "S", "black", 8, 16, true))
	p1.Ptype = 'T'
	p2.Ptype = 'T'
	p1.Firstfaceup = len(p1.Cards) - 1
	p2.Firstfaceup = len(p2.Cards) - 1
	p2.DoMove(&p1, p2.Firstfaceup)
	if len(p1.Cards) != 2 {
		t.Errorf("expected 2 but was %d", len(p1.Cards))
	}
	if len(p2.Cards) != 2 {
		t.Errorf("expected 2 but was %d", len(p2.Cards))
	}
	if p2.Firstfaceup != 1 {
		t.Errorf("First faceup should be 1 but is %d", p2.Firstfaceup)
	}
	p2.Cards = append(p1.Cards, generic.NewCard("8", "S", "black", 8, 16, true))
	p2.DoMove(&p1, 2)
	if p2.Firstfaceup != 1 {
		t.Errorf("First faceup should be 1 but is %d", p2.Firstfaceup)
	}
}

// TestMoveToRevealsNextCard tests MoveToRevealsNextCard.
// It accepts parameters t *testing.T.
// It returns no value.
func TestMoveToRevealsNextCard(t *testing.T) {
	source := Pile{
		Stack: generic.Stack{Cards: []generic.Card{
			generic.NewCard("Q", "S", "black", 12, 16, false),
			generic.NewCard("J", "H", "red", 11, 8, true),
		}},
		Firstfaceup: 1,
		Ptype:       Tableau,
	}
	target := Pile{Ptype: Tableau}

	if !source.MoveTo(&target, 1) {
		t.Fatal("MoveTo should accept a valid suffix")
	}
	if len(source.Cards) != 1 || !source.Cards[0].Faceup {
		t.Fatalf("source should reveal its remaining card: %+v", source)
	}
	if len(target.Cards) != 1 || target.Cards[0].Rank != "J" {
		t.Fatalf("target received the wrong cards: %+v", target)
	}
}

// TestMoveStart tests MoveStart.
// It accepts parameters t *testing.T.
// It returns no value.
func TestMoveStart(t *testing.T) {
	pile := Pile{
		Stack:       generic.Stack{Cards: make([]generic.Card, 4)},
		Firstfaceup: 2,
	}
	tests := []struct {
		count int
		want  int
		ok    bool
	}{
		{count: 0, want: 2, ok: true},
		{count: 1, want: 3, ok: true},
		{count: 2, want: 2, ok: true},
		{count: 4, want: 0, ok: false},
		{count: 5, want: 0, ok: false},
	}
	for _, test := range tests {
		got, ok := pile.MoveStart(test.count)
		if got != test.want || ok != test.ok {
			t.Errorf("MoveStart(%d) = (%d, %t), want (%d, %t)", test.count, got, ok, test.want, test.ok)
		}
	}
}

// TestApplyMove tests ApplyMove.
// It accepts parameters t *testing.T.
// It returns no value.
func TestApplyMove(t *testing.T) {
	piles := []Pile{
		{
			Stack:       generic.Stack{Cards: []generic.Card{generic.NewCard("Q", "H", "red", 12, 8, true)}},
			Firstfaceup: 0,
			Ptype:       Tableau,
		},
		{
			Stack:       generic.Stack{Cards: []generic.Card{generic.NewCard("K", "S", "black", 13, 16, true)}},
			Firstfaceup: 0,
			Ptype:       Tableau,
		},
	}
	if !ApplyMove(piles, Move{From: 0, To: 1, Count: 1}, func(from, to *Pile, index int) bool {
		return from.Cards[index].Rvalue+1 == to.Cards[len(to.Cards)-1].Rvalue
	}) {
		t.Fatal("ApplyMove should accept a valid move")
	}
	if len(piles[0].Cards) != 0 || len(piles[1].Cards) != 2 {
		t.Fatalf("unexpected piles after move: %+v", piles)
	}
	if ApplyMove(piles, Move{From: 0, To: 1, Count: 1}, func(from, to *Pile, index int) bool {
		return from.Cards[index].Rvalue+1 == to.Cards[len(to.Cards)-1].Rvalue
	}) {
		t.Fatal("ApplyMove should reject an empty source")
	}
}
