// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
package generic

import "testing"

// TestStackMoveTo tests StackMoveTo.
// It accepts parameters t *testing.T.
// It returns no value.
func TestStackMoveTo(t *testing.T) {
	source := Stack{Cards: []Card{
		NewCard("Q", "S", "black", 12, 16, false),
		NewCard("J", "H", "red", 11, 8, true),
	}}
	target := Stack{}

	if !source.MoveTo(&target, 1) {
		t.Fatal("MoveTo should accept a valid suffix")
	}
	if len(source.Cards) != 1 || len(target.Cards) != 1 {
		t.Fatalf("unexpected stack sizes: source=%d target=%d", len(source.Cards), len(target.Cards))
	}
	if target.Cards[0].Rank != "J" {
		t.Fatalf("target received the wrong card: %+v", target.Cards[0])
	}
}
