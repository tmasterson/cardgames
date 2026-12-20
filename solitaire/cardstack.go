// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
//
// Package solitaire is a set of types and functions useful for all solitaire games.
// A possible exception is something like spider.
package solitaire

import (
	"github.com/tmasterson/cardgames/generic"
)

// PileType identifies the role of a pile in a solitaire game.
type PileType rune

const (
	Tableau    PileType = 'T'
	Waste      PileType = 'W'
	Foundation PileType = 'A'
)

// Move describes a transfer between two piles. Count is the number of cards
// requested from the end of the source; zero moves its visible suffix.
type Move struct {
	From  int
	To    int
	Count int
}

// MoveValidator determines whether a move is legal for a particular game.
type MoveValidator func(from, to *Pile, index int) bool

// Pile is the base for all card stacks.
// Could possibly be made into a generic hand and moved to the generic package
type Pile struct {
	Cards       []generic.Card
	Firstfaceup int
	Ptype       PileType
}

// ApplyMove validates and applies a move to a set of piles.
func ApplyMove(piles []Pile, move Move, validate MoveValidator) bool {
	if move.From < 0 || move.From >= len(piles) ||
		move.To < 0 || move.To >= len(piles) ||
		move.From == move.To || validate == nil {
		return false
	}
	start, ok := piles[move.From].MoveStart(move.Count)
	if !ok || !validate(&piles[move.From], &piles[move.To], start) {
		return false
	}
	return piles[move.From].MoveTo(&piles[move.To], start)
}

// Add adds a card or cards to a pile
func (p *Pile) Add(c []generic.Card) {
	wasEmpty := len(p.Cards) == 0
	p.Cards = append(p.Cards, c...)
	if wasEmpty && len(p.Cards) > 0 {
		p.Firstfaceup = 0
	}
}

// Reduce Removes one or more cards from a pile.
func (p *Pile) Reduce(n int) {
	if n < 0 || n > len(p.Cards) {
		return
	}
	p.Cards = p.Cards[:n]
	if len(p.Cards) == 0 {
		p.Firstfaceup = 0
	} else if p.Firstfaceup >= len(p.Cards) {
		p.Firstfaceup = len(p.Cards) - 1
	}
}

// ChangeFirstFaceUp  Sets the first faceup card in a Pile.
func (p *Pile) ChangeFirstFaceUp() {
	if len(p.Cards) > 0 {
		if p.Firstfaceup >= len(p.Cards) {
			p.Firstfaceup = len(p.Cards) - 1
		} else if p.Firstfaceup > 0 {
			p.Firstfaceup--
		}
		p.Cards[p.Firstfaceup].Turn()
	} else {
		p.Firstfaceup = 0
	}
}

// DoMove  Does the actual moving of cards from one Pile to another.
func (p *Pile) DoMove(to *Pile, index int) {
	p.MoveTo(to, index)
}

// MoveTo transfers the suffix beginning at index to another pile.
func (p *Pile) MoveTo(to *Pile, index int) bool {
	if to == nil || to == p || index < 0 || index >= len(p.Cards) {
		return false
	}
	reveal := index <= p.Firstfaceup
	to.Add(p.Cards[index:])
	p.Cards = p.Cards[:index]
	if len(p.Cards) == 0 {
		p.Firstfaceup = 0
	} else if reveal {
		if p.Firstfaceup >= len(p.Cards) {
			p.Firstfaceup = len(p.Cards) - 1
		} else if p.Firstfaceup > 0 {
			p.Firstfaceup--
		}
		p.Cards[p.Firstfaceup].Turn()
	}
	return true
}

// MoveStart converts a requested card count into the source index.
// A non-positive count means the visible suffix beginning at Firstfaceup.
func (p *Pile) MoveStart(count int) (int, bool) {
	if len(p.Cards) == 0 {
		return 0, false
	}
	if count <= 0 {
		if p.Firstfaceup < 0 || p.Firstfaceup >= len(p.Cards) {
			return 0, false
		}
		return p.Firstfaceup, true
	}
	if count > len(p.Cards) {
		return 0, false
	}
	return len(p.Cards) - count, true
}
