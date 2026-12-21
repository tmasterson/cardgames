// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"github.com/tmasterson/cardgames/generic"
	"github.com/tmasterson/cardgames/solitaire"
	klondikegame "github.com/tmasterson/cardgames/solitaire/klondike/game"
)

const (
	tableauCount    = klondikegame.TableauCount
	wastePile       = klondikegame.WastePile
	firstFoundation = klondikegame.FirstFoundation
	foundationCount = klondikegame.FoundationCount
	pileCount       = klondikegame.PileCount
)

type variantConfig struct {
	wasteSize int
	maxPasses int
}

type move struct {
	from           int
	to             int
	pass           int
	count          int
	deal           bool
	autoFoundation bool
}

func configForVariant(variant int) variantConfig {
	config := (klondikegame.DefaultRules{}).Config(variant)
	return variantConfig{wasteSize: config.WasteSize, maxPasses: config.MaxPasses}
}

func foundationForSuit(suit string) int {
	return klondikegame.FoundationForSuit(suit)
}

func checkMove(from, to *solitaire.Pile, index int) bool {
	return (klondikegame.DefaultRules{}).ValidateMove(from, to, index)
}

func dealToWasteVariant(stacks []solitaire.Pile, deck *generic.Deck, pass, variant int) int {
	return (klondikegame.DefaultRules{}).DealToWaste(stacks, deck, pass, variant)
}

func moveCards(stacks []solitaire.Pile, cm move) move {
	if cm.from > -1 && cm.to > -1 {
		applyMove(stacks, cm)
		cm.from = -1
		cm.to = -1
		cm.count = 0
	}
	return cm
}

func applyMove(stacks []solitaire.Pile, cm move) bool {
	return (klondikegame.DefaultRules{}).ApplyMove(stacks, solitaire.Move{
		From:  cm.from,
		To:    cm.to,
		Count: cm.count,
	})
}

type game struct {
	variant int
	config  variantConfig
	deck    generic.Deck
	stacks  []solitaire.Pile
	move    move
	rules   klondikegame.Rules
	core    *klondikegame.Game
}

func newGame(variant int) *game {
	return gameFromCore(klondikegame.New(variant, nil))
}

func newGameWithDeck(variant int, deck generic.Deck) *game {
	return gameFromCore(klondikegame.NewWithDeck(variant, deck, nil))
}

func gameFromCore(core *klondikegame.Game) *game {
	return &game{
		variant: core.Variant,
		config: variantConfig{
			wasteSize: core.Config.WasteSize,
			maxPasses: core.Config.MaxPasses,
		},
		deck:   core.Deck,
		stacks: core.Stacks,
		move: move{
			from:  core.Move.From,
			to:    core.Move.To,
			pass:  core.Move.Pass,
			count: core.Move.Count,
		},
		rules: core.Rules,
		core:  core,
	}
}

func (g *game) syncCore() {
	if g.rules == nil {
		g.rules = klondikegame.DefaultRules{}
	}
	g.core = &klondikegame.Game{
		Variant: g.variant,
		Config: klondikegame.VariantConfig{
			WasteSize: g.config.wasteSize,
			MaxPasses: g.config.maxPasses,
		},
		Deck:   g.deck,
		Stacks: g.stacks,
		Move: klondikegame.Move{
			From:           g.move.from,
			To:             g.move.to,
			Pass:           g.move.pass,
			Count:          g.move.count,
			Deal:           g.move.deal,
			AutoFoundation: g.move.autoFoundation,
		},
		Rules: g.rules,
	}
}

func (g *game) syncFromCore() {
	g.variant = g.core.Variant
	g.config = variantConfig{
		wasteSize: g.core.Config.WasteSize,
		maxPasses: g.core.Config.MaxPasses,
	}
	g.deck = g.core.Deck
	g.stacks = g.core.Stacks
	g.move = move{
		from:  g.core.Move.From,
		to:    g.core.Move.To,
		pass:  g.core.Move.Pass,
		count: g.core.Move.Count,
	}
	g.rules = g.core.Rules
}

func (g *game) moveAllToFoundations() {
	g.syncCore()
	g.core.Rules.MoveAllToFoundations(g.core.Stacks)
	g.syncFromCore()
}

func (g *game) apply(action move) bool {
	debugLogger.Printf("apply action from=%d to=%d count=%d deal=%t auto-foundation=%t", action.from, action.to, action.count, action.deal, action.autoFoundation)
	g.syncCore()
	applied := g.core.Apply(klondikegame.Move{
		From:           action.from,
		To:             action.to,
		Pass:           action.pass,
		Count:          action.count,
		Deal:           action.deal,
		AutoFoundation: action.autoFoundation,
	})
	g.syncFromCore()
	debugLogger.Printf("action applied=%t pass=%d deck-position=%d", applied, g.move.pass, g.deck.LastDealt)
	return applied
}

func gameWon(g *game) bool {
	g.syncCore()
	return g.core.Won()
}
