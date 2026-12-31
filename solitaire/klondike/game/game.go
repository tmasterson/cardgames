// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only

// Package game contains the reusable Klondike game engine.
package game

import (
	"github.com/tmasterson/cardgames/generic"
	"github.com/tmasterson/cardgames/solitaire"
)

const (
	// TableauCount is the number of tableau piles.
	TableauCount = 7
	// WastePile is the index of the waste pile.
	WastePile = TableauCount
	// FirstFoundation is the index of the first foundation pile.
	FirstFoundation = WastePile + 1
	// FoundationCount is the number of foundation piles.
	FoundationCount = 4
	// PileCount is the total number of piles.
	PileCount = FirstFoundation + FoundationCount
)

// VariantConfig describes the waste-deal rules for a variant.
type VariantConfig struct {
	WasteSize int
	MaxPasses int
}

// Move describes a requested change to the game state.
type Move struct {
	From           int
	To             int
	Pass           int
	Count          int
	Deal           bool
	AutoFoundation bool
}

// Rules contains the game-specific decisions and state transitions used by a
// Klondike game.
type Rules interface {
	Config(variant int) VariantConfig
	ValidateMove(from, to *solitaire.Pile, index int) bool
	DealToWaste(stacks []solitaire.Pile, deck *generic.Deck, pass, variant int) int
	ApplyMove(stacks []solitaire.Pile, move solitaire.Move) bool
	MoveAllToFoundations(stacks []solitaire.Pile)
	Won(stacks []solitaire.Pile) bool
}

// DefaultRules implements standard Klondike rules.
type DefaultRules struct{}

// Config returns the configuration for a waste-deal variant.
func (DefaultRules) Config(variant int) VariantConfig {
	switch variant {
	case 1:
		return VariantConfig{WasteSize: 1, MaxPasses: 1}
	case 3:
		return VariantConfig{WasteSize: 3, MaxPasses: 3}
	default:
		return VariantConfig{}
	}
}

// FoundationForSuit returns the foundation pile for a suit, or -1 for an
// unknown suit.
func FoundationForSuit(suit string) int {
	switch suit {
	case "S":
		return FirstFoundation
	case "H":
		return FirstFoundation + 1
	case "D":
		return FirstFoundation + 2
	case "C":
		return FirstFoundation + 3
	default:
		return -1
	}
}

// ValidateMove determines whether a card can move between two piles.
func (DefaultRules) ValidateMove(from, to *solitaire.Pile, index int) bool {
	if from == nil || to == nil || index < 0 || index >= len(from.Cards) ||
		len(from.Cards) == 0 || from.Ptype == solitaire.Foundation {
		return false
	}
	card1 := from.Cards[index]
	var card2 generic.Card
	if len(to.Cards) > 0 {
		card2 = to.Cards[len(to.Cards)-1]
	}
	switch to.Ptype {
	case solitaire.Tableau:
		return (card1.Rvalue == card2.Rvalue-1 &&
			card1.Color != card2.Color && card1.Faceup && card2.Faceup) ||
			(card1.Rvalue == 13 && card2.Rvalue == 0 && card1.Faceup)
	case solitaire.Foundation:
		return card1.Faceup &&
			((card1.Rvalue == 1 && card2.Rvalue == 0) ||
				(card1.Rvalue-1 == card2.Rvalue && card1.Suit == card2.Suit))
	default:
		return false
	}
}

// DealToWaste deals the next waste group and recycles the waste when needed.
func (r DefaultRules) DealToWaste(stacks []solitaire.Pile, deck *generic.Deck, pass, variant int) int {
	if len(stacks) <= WastePile || deck == nil {
		return pass
	}
	waste := &stacks[WastePile]
	if len(waste.Cards) > 0 {
		waste.Cards[waste.Firstfaceup].Turn()
	}
	if deck.AllDealt {
		deck.Cards = append(deck.Cards[:0], waste.Cards...)
		deck.LastDealt = 0
		deck.AllDealt = false
		waste.Cards = waste.Cards[:0]
		pass++
	}
	waste.Cards = append(waste.Cards, deck.Deal(variant, 1)...)
	waste.Firstfaceup = len(waste.Cards) - 1
	return pass
}

// ApplyMove validates and applies a move using the default rules.
func (r DefaultRules) ApplyMove(stacks []solitaire.Pile, move solitaire.Move) bool {
	if move.To >= 0 && move.To < len(stacks) &&
		stacks[move.To].Ptype == solitaire.Foundation {
		if move.Count == 0 {
			move.Count = 1
		} else if move.Count != 1 {
			return false
		}
	}
	return solitaire.ApplyMove(stacks, move, r.ValidateMove)
}

// MoveAllToFoundations moves every currently available card to its foundation.
func (r DefaultRules) MoveAllToFoundations(stacks []solitaire.Pile) {
	for {
		moved := false
		for source := 0; source <= WastePile && source < len(stacks); source++ {
			if len(stacks[source].Cards) == 0 {
				continue
			}
			card := stacks[source].Cards[len(stacks[source].Cards)-1]
			target := FoundationForSuit(card.Suit)
			if target < FirstFoundation || target >= len(stacks) {
				continue
			}
			if r.ApplyMove(stacks, solitaire.Move{From: source, To: target, Count: 1}) {
				moved = true
			}
		}
		if !moved {
			return
		}
	}
}

// Won reports whether all cards are in the foundations.
func (DefaultRules) Won(stacks []solitaire.Pile) bool {
	total := 0
	for i := FirstFoundation; i < FirstFoundation+FoundationCount && i < len(stacks); i++ {
		total += len(stacks[i].Cards)
	}
	return total == 52
}

// Game is reusable Klondike state and transition logic.
type Game struct {
	Variant int
	Config  VariantConfig
	Deck    generic.Deck
	Stacks  []solitaire.Pile
	Move    Move
	Rules   Rules
}

// New creates a shuffled Klondike game using the supplied rules, or the
// standard rules when rules is nil.
func New(variant int, rules Rules) *Game {
	deck := generic.NewDeck()
	deck.Shuffle()
	return NewWithDeck(variant, deck, rules)
}

// NewWithDeck creates a deterministic Klondike game from a supplied deck.
func NewWithDeck(variant int, deck generic.Deck, rules Rules) *Game {
	if rules == nil {
		rules = DefaultRules{}
	}
	g := &Game{
		Variant: variant,
		Config:  rules.Config(variant),
		Deck:    deck,
		Stacks:  make([]solitaire.Pile, PileCount),
		Move:    Move{From: -1, To: -1},
		Rules:   rules,
	}
	for i := range g.Deck.Cards {
		if g.Deck.Cards[i].Rvalue == 14 {
			g.Deck.Cards[i].Rvalue = 1
		}
	}
	for i := 0; i < TableauCount; i++ {
		g.Stacks[i].Cards = g.Deck.Deal(i+1, 1)
		g.Stacks[i].Firstfaceup = len(g.Stacks[i].Cards) - 1
		g.Stacks[i].Ptype = solitaire.Tableau
	}
	g.Stacks[WastePile].Cards = g.Deck.Deal(g.Config.WasteSize, 1)
	g.Stacks[WastePile].Ptype = solitaire.Waste
	g.Stacks[WastePile].Firstfaceup = len(g.Stacks[WastePile].Cards) - 1
	for i := FirstFoundation; i < PileCount; i++ {
		g.Stacks[i].Ptype = solitaire.Foundation
	}
	return g
}

// Apply applies a deal, move, or automatic-foundation action.
func (g *Game) Apply(action Move) bool {
	action.Pass = g.Move.Pass
	applied := false
	if action.Deal {
		g.Move.Pass = g.Rules.DealToWaste(g.Stacks, &g.Deck, g.Move.Pass, g.Config.WasteSize)
		action.Pass = g.Move.Pass
		action.Deal = false
		action.From = -1
		action.To = -1
		action.Count = 0
		applied = true
	}
	if action.AutoFoundation {
		g.Rules.MoveAllToFoundations(g.Stacks)
		action.AutoFoundation = false
		action.From = -1
		action.To = -1
		action.Count = 0
		g.Move = action
		return true
	}
	if action.From > -1 && action.To > -1 {
		applied = g.Rules.ApplyMove(g.Stacks, solitaire.Move{
			From:  action.From,
			To:    action.To,
			Count: action.Count,
		})
		action.From = -1
		action.To = -1
		action.Count = 0
		g.Move = action
		return applied
	}
	g.Move = moveCards(g.Stacks, action, g.Rules)
	return applied
}

func moveCards(stacks []solitaire.Pile, action Move, rules Rules) Move {
	if action.From > -1 && action.To > -1 {
		rules.ApplyMove(stacks, solitaire.Move{
			From:  action.From,
			To:    action.To,
			Count: action.Count,
		})
		action.From = -1
		action.To = -1
		action.Count = 0
	}
	return action
}

// Won reports whether the game has been won.
func (g *Game) Won() bool {
	return g.Rules.Won(g.Stacks)
}
