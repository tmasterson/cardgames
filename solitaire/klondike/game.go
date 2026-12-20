// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"github.com/tmasterson/cardgames/generic"
	"github.com/tmasterson/cardgames/solitaire"
)

const (
	tableauCount    = 7
	wastePile       = tableauCount
	firstFoundation = wastePile + 1
	foundationCount = 4
	pileCount       = firstFoundation + foundationCount
)

type variantConfig struct {
	wasteSize int
	maxPasses int
}

// configForVariant performs the config for variant operation.
// It accepts parameters variant int.
// It returns variantConfig.
func configForVariant(variant int) variantConfig {
	switch variant {
	case 1:
		return variantConfig{wasteSize: 1, maxPasses: 1}
	case 3:
		return variantConfig{wasteSize: 3, maxPasses: 3}
	default:
		return variantConfig{}
	}
}

// move describes a requested change to the game state. Input handling creates
// moves; game.apply applies them without depending on the terminal UI.
type move struct {
	from           int
	to             int
	pass           int
	count          int
	deal           bool
	autoFoundation bool
}

// foundationForSuit performs the foundation for suit operation.
// It accepts parameters suit string.
// It returns int.
func foundationForSuit(suit string) int {
	switch suit {
	case "S":
		return firstFoundation
	case "H":
		return firstFoundation + 1
	case "D":
		return firstFoundation + 2
	case "C":
		return firstFoundation + 3
	default:
		return -1
	}
}

// checkMove performs the check move operation.
// It accepts parameters from, to *solitaire.Pile, index int.
// It returns bool.
func checkMove(from, to *solitaire.Pile, index int) bool {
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
		return (card1.Rvalue == 1 && card2.Rvalue == 0) ||
			(card1.Rvalue-1 == card2.Rvalue && card1.Suit == card2.Suit)
	default:
		return false
	}
}

// dealToWasteVariant performs the deal to waste variant operation.
// It accepts parameters stacks []solitaire.Pile, deck *generic.Deck, pass, variant int.
// It returns int.
func dealToWasteVariant(stacks []solitaire.Pile, deck *generic.Deck, pass, variant int) int {
	waste := &stacks[wastePile]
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

// moveCards performs the move cards operation.
// It accepts parameters stacks []solitaire.Pile, cm move.
// It returns move.
func moveCards(stacks []solitaire.Pile, cm move) move {
	if cm.from > -1 && cm.to > -1 {
		applyMove(stacks, cm)
		cm.from = -1
		cm.to = -1
		cm.count = 0
	}
	return cm
}

// applyMove performs the apply move operation.
// It accepts parameters stacks []solitaire.Pile, cm move.
// It returns bool.
func applyMove(stacks []solitaire.Pile, cm move) bool {
	if cm.from < 0 || cm.to < 0 {
		return false
	}
	return solitaire.ApplyMove(stacks, solitaire.Move{
		From:  cm.from,
		To:    cm.to,
		Count: cm.count,
	}, checkMove)
}

// moveAllToFoundations performs the move all to foundations operation.
// It accepts no input parameters.
// It returns no value.
func (g *game) moveAllToFoundations() {
	for {
		moved := false
		for source := 0; source <= wastePile; source++ {
			if len(g.stacks[source].Cards) == 0 {
				continue
			}
			card := g.stacks[source].Cards[len(g.stacks[source].Cards)-1]
			target := foundationForSuit(card.Suit)
			if target < firstFoundation {
				continue
			}
			if solitaire.ApplyMove(g.stacks, solitaire.Move{
				From:  source,
				To:    target,
				Count: 1,
			}, checkMove) {
				moved = true
			}
		}
		if !moved {
			return
		}
	}
}

type game struct {
	variant int
	config  variantConfig
	deck    generic.Deck
	stacks  []solitaire.Pile
	move    move
}

// newGame performs the new game operation.
// It accepts parameters variant int.
// It returns *game.
func newGame(variant int) *game {
	deck := generic.NewDeck()
	deck.Shuffle()
	return newGameWithDeck(variant, deck)
}

// newGameWithDeck performs the new game with deck operation.
// It accepts parameters variant int, deck generic.Deck.
// It returns *game.
func newGameWithDeck(variant int, deck generic.Deck) *game {
	g := &game{
		variant: variant,
		config:  configForVariant(variant),
		deck:    deck,
		stacks:  make([]solitaire.Pile, pileCount),
		move:    move{from: -1, to: -1},
	}
	for i := range g.deck.Cards {
		if g.deck.Cards[i].Rvalue == 14 {
			g.deck.Cards[i].Rvalue = 1
		}
	}
	for i := 0; i < tableauCount; i++ {
		g.stacks[i].Cards = g.deck.Deal(i+1, 1)
		g.stacks[i].Firstfaceup = len(g.stacks[i].Cards) - 1
		g.stacks[i].Ptype = solitaire.Tableau
	}
	g.stacks[wastePile].Cards = g.deck.Deal(g.config.wasteSize, 1)
	g.stacks[wastePile].Ptype = solitaire.Waste
	g.stacks[wastePile].Firstfaceup = len(g.stacks[wastePile].Cards) - 1
	for i := firstFoundation; i < pileCount; i++ {
		g.stacks[i].Ptype = solitaire.Foundation
	}
	return g
}

// apply performs the apply operation.
// It accepts parameters action move.
// It returns bool.
func (g *game) apply(action move) bool {
	debugLogger.Printf("apply action from=%d to=%d count=%d deal=%t auto-foundation=%t", action.from, action.to, action.count, action.deal, action.autoFoundation)
	action.pass = g.move.pass
	applied := false
	if action.deal {
		g.move.pass = dealToWasteVariant(g.stacks, &g.deck, g.move.pass, g.config.wasteSize)
		action.pass = g.move.pass
		debugLogger.Printf("dealt waste size=%d pass=%d deck-position=%d", len(g.stacks[wastePile].Cards), g.move.pass, g.deck.LastDealt)
		action.deal = false
		action.from = -1
		action.to = -1
		action.count = 0
		applied = true
	}
	if action.autoFoundation {
		g.moveAllToFoundations()
		debugLogger.Printf("auto-foundation complete")
		action.autoFoundation = false
		action.from = -1
		action.to = -1
		action.count = 0
		g.move = action
		return true
	}
	if action.from > -1 && action.to > -1 {
		applied = applyMove(g.stacks, action)
		debugLogger.Printf("move from=%d to=%d applied=%t", action.from, action.to, applied)
		action.from = -1
		action.to = -1
		action.count = 0
		g.move = action
		return applied
	}
	g.move = moveCards(g.stacks, action)
	return applied
}
