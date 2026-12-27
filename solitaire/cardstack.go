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

// Pile is a solitaire card stack with visibility and pile-type metadata.
type Pile struct {
	generic.Stack
	Firstfaceup int
	Ptype       PileType
}

// ApplyMove applies  move.
// It accepts parameters piles []Pile, move Move, validate MoveValidator.
// It returns bool.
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

// Add performs the add operation.
// It accepts parameters c []generic.Card.
// It returns no value.
func (p *Pile) Add(c []generic.Card) {
	wasEmpty := len(p.Cards) == 0
	p.Stack.Add(c)
	if wasEmpty && len(p.Cards) > 0 {
		p.Firstfaceup = 0
	}
}

// Reduce performs the reduce operation.
// It accepts parameters n int.
// It returns no value.
func (p *Pile) Reduce(n int) {
	p.Stack.Reduce(n)
	if len(p.Cards) == 0 {
		p.Firstfaceup = 0
	} else if p.Firstfaceup >= len(p.Cards) {
		p.Firstfaceup = len(p.Cards) - 1
	}
}

// ChangeFirstFaceUp performs the change first face up operation.
// It accepts no input parameters.
// It returns no value.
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

// DoMove moves cards or focus as described by DoMove.
// It accepts parameters to *Pile, index int.
// It returns no value.
func (p *Pile) DoMove(to *Pile, index int) {
	p.MoveTo(to, index)
}

// MoveTo moves cards or focus as described by MoveTo.
// It accepts parameters to *Pile, index int.
// It returns bool.
func (p *Pile) MoveTo(to *Pile, index int) bool {
	if to == nil || to == p || index < 0 || index >= len(p.Cards) {
		return false
	}
	reveal := index <= p.Firstfaceup
	wasEmpty := len(to.Cards) == 0
	if !p.Stack.MoveTo(&to.Stack, index) {
		return false
	}
	if wasEmpty && len(to.Cards) > 0 {
		to.Firstfaceup = 0
	}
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

// MoveStart moves cards or focus as described by MoveStart.
// It accepts parameters count int.
// It returns (int, bool).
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
	start := len(p.Cards) - count
	if start < p.Firstfaceup {
		return 0, false
	}
	return start, true
}
