// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
package generic

// Stack is an ordered collection of cards.
type Stack struct {
	Cards []Card
}

// Add performs the add operation.
// It accepts parameters cards []Card.
// It returns no value.
func (s *Stack) Add(cards []Card) {
	s.Cards = append(s.Cards, cards...)
}

// Reduce performs the reduce operation.
// It accepts parameters n int.
// It returns no value.
func (s *Stack) Reduce(n int) {
	if n < 0 || n > len(s.Cards) {
		return
	}
	s.Cards = s.Cards[:n]
}

// MoveTo moves cards or focus as described by MoveTo.
// It accepts parameters to *Stack, index int.
// It returns bool.
func (s *Stack) MoveTo(to *Stack, index int) bool {
	if to == nil || to == s || index < 0 || index >= len(s.Cards) {
		return false
	}
	to.Add(s.Cards[index:])
	s.Cards = s.Cards[:index]
	return true
}
