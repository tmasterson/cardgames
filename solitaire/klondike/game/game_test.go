// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
package game

import (
	"testing"

	"github.com/tmasterson/cardgames/generic"
	"github.com/tmasterson/cardgames/solitaire"
)

type recordingRules struct {
	DefaultRules
	deals int
}

func (r *recordingRules) DealToWaste(stacks []solitaire.Pile, deck *generic.Deck, pass, variant int) int {
	r.deals++
	return r.DefaultRules.DealToWaste(stacks, deck, pass, variant)
}

func TestNewWithDeckInjectsRules(t *testing.T) {
	rules := &recordingRules{}
	g := NewWithDeck(1, generic.NewDeck(), rules)

	if g.Rules != rules {
		t.Fatal("game did not retain the injected rules")
	}
	if g.Config != (VariantConfig{WasteSize: 1, MaxPasses: 1}) {
		t.Fatalf("unexpected variant config: %+v", g.Config)
	}
	if len(g.Stacks) != PileCount {
		t.Fatalf("got %d piles, want %d", len(g.Stacks), PileCount)
	}

	if !g.Apply(Move{Deal: true}) {
		t.Fatal("deal was not applied")
	}
	if rules.deals != 1 {
		t.Fatalf("injected deal rule called %d times, want 1", rules.deals)
	}
}

func TestDefaultRulesPreserveKlondikeSetup(t *testing.T) {
	g := NewWithDeck(3, generic.NewDeck(), nil)

	if len(g.Stacks[WastePile].Cards) != 3 {
		t.Fatalf("waste has %d cards, want 3", len(g.Stacks[WastePile].Cards))
	}
	if g.Stacks[WastePile].Ptype != solitaire.Waste {
		t.Fatalf("waste type is %v, want %v", g.Stacks[WastePile].Ptype, solitaire.Waste)
	}
	if g.Stacks[TableauCount-1].Firstfaceup != TableauCount-1 {
		t.Fatalf("last tableau first face-up index is %d, want %d", g.Stacks[TableauCount-1].Firstfaceup, TableauCount-1)
	}
}
