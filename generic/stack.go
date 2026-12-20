// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
package generic

// Stack is an ordered collection of cards.
type Stack struct {
	Cards []Card
}

// Add appends one or more cards to the stack.
func (s *Stack) Add(cards []Card) {
	s.Cards = append(s.Cards, cards...)
}

// Reduce keeps the first n cards in the stack.
func (s *Stack) Reduce(n int) {
	if n < 0 || n > len(s.Cards) {
		return
	}
	s.Cards = s.Cards[:n]
}

// MoveTo transfers the suffix beginning at index to another stack.
func (s *Stack) MoveTo(to *Stack, index int) bool {
	if to == nil || to == s || index < 0 || index >= len(s.Cards) {
		return false
	}
	to.Add(s.Cards[index:])
	s.Cards = s.Cards[:index]
	return true
}
