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

func moveCards(stacks []solitaire.Pile, cm move) move {
	if cm.from > -1 && cm.to > -1 {
		solitaire.ApplyMove(stacks, solitaire.Move{
			From:  cm.from,
			To:    cm.to,
			Count: cm.count,
		}, checkMove)
		cm.from = -1
		cm.to = -1
		cm.count = 0
	}
	return cm
}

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

func newGame(variant int) *game {
	deck := generic.NewDeck()
	deck.Shuffle()
	return newGameWithDeck(variant, deck)
}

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

func (g *game) apply(action move) {
	if action.deal {
		g.move.pass = dealToWasteVariant(g.stacks, &g.deck, g.move.pass, g.config.wasteSize)
		action.deal = false
	}
	if action.autoFoundation {
		g.moveAllToFoundations()
		action.autoFoundation = false
		action.from = -1
		action.to = -1
		action.count = 0
		g.move = action
		return
	}
	g.move = moveCards(g.stacks, action)
}
