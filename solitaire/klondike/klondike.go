// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
//
// This command provides a curses-style terminal interface for Klondike using
// tcell. It supports both the one-card and three-card waste variants.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
	"unicode"

	"github.com/gdamore/tcell"
	"github.com/tmasterson/cardgames/generic"
	"github.com/tmasterson/cardgames/solitaire"
	"github.com/tmasterson/cardgames/terminalui"
)

// box defines the coordinates of a board area and its card display position.
type box struct {
	title                     string
	leftX, rightX, topY, botY int
	cardArea                  int
	style                     tcell.Style
}

type screenLayout struct {
	waste       box
	foundations [foundationCount]box
	tableau     box
}

const (
	minimumScreenWidth   = 40
	minimumScreenHeight  = 21
	standardScreenWidth  = 80
	standardScreenHeight = 25
)

type uiState struct {
	focus    int
	selected int
	count    int
	message  string
	help     bool
	confirm  bool
	restart  bool
	quit     bool
}

type commandOptions struct {
	variant      int
	logPath      string
	voice        bool
	voiceCommand string
}

func parseCommandOptions(args []string) (commandOptions, error) {
	options := commandOptions{}
	flags := flag.NewFlagSet("klondike", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	flags.IntVar(&options.variant, "v", 3, "Variant of klondike 1 or 3")
	flags.StringVar(&options.logPath, "log", "", "append debug logging to FILE")
	flags.BoolVar(&options.voice, "voice", false, "enable self-voicing")
	flags.StringVar(&options.voiceCommand, "voice-command", "espeak", "speech command used with -voice")
	if err := flags.Parse(args); err != nil {
		return commandOptions{}, err
	}
	if options.variant != 1 && options.variant != 3 {
		return commandOptions{}, fmt.Errorf("variant must be 1 or 3")
	}
	return options, nil
}

// newUIState performs the new uistate operation.
// It accepts no input parameters.
// It returns uiState.
func newUIState() uiState {
	return uiState{
		focus:    0,
		selected: -1,
		message:  "Select a pile with Enter or move focus with arrows/hjkl.",
	}
}

// pileLabel performs the pile label operation.
// It accepts parameters index int.
// It returns string.
func pileLabel(index int) string {
	switch {
	case index >= 0 && index < tableauCount:
		return fmt.Sprintf("Tableau %d", index+1)
	case index == wastePile:
		return "Waste"
	case index == firstFoundation:
		return "Foundation Spades"
	case index == firstFoundation+1:
		return "Foundation Hearts"
	case index == firstFoundation+2:
		return "Foundation Diamonds"
	case index == firstFoundation+3:
		return "Foundation Clubs"
	default:
		return "Unknown pile"
	}
}

// focusOrder performs the focus order operation.
// It accepts no input parameters.
// It returns []int.
func focusOrder() []int {
	order := []int{wastePile, firstFoundation, firstFoundation + 1, firstFoundation + 2, firstFoundation + 3}
	for i := 0; i < tableauCount; i++ {
		order = append(order, i)
	}
	return order
}

// moveFocus performs the move focus operation.
// It accepts parameters step int.
// It returns no value.
func (ui *uiState) moveFocus(step int) {
	ui.focus, ui.message = terminalui.MoveFocus(ui.focus, step, focusOrder(), pileLabel)
}

// cardDescription performs the card description operation.
// It accepts parameters card generic.Card.
// It returns string.
func cardDescription(card generic.Card) string {
	if !card.Faceup {
		return "face-down card"
	}
	return card.Rank + card.Suit
}

func spokenCardDescription(card generic.Card) string {
	ranks := map[string]string{
		"A": "Ace", "2": "Two", "3": "Three", "4": "Four", "5": "Five",
		"6": "Six", "7": "Seven", "8": "Eight", "9": "Nine", "T": "Ten",
		"J": "Jack", "Q": "Queen", "K": "King",
	}
	suits := map[string]string{
		"S": "Spades", "H": "Hearts", "D": "Diamonds", "C": "Clubs",
	}
	rank, ok := ranks[card.Rank]
	if !ok {
		rank = card.Rank
	}
	suit, ok := suits[card.Suit]
	if !ok {
		suit = card.Suit
	}
	return rank + " of " + suit
}

func focusedCardsSpeech(g *game, index int) string {
	if g == nil || index < 0 || index >= len(g.stacks) {
		return "Unknown pile."
	}
	pile := g.stacks[index]
	if len(pile.Cards) == 0 {
		return pileLabel(index) + " is empty."
	}
	start := len(pile.Cards) - 1
	if pile.Ptype == solitaire.Tableau {
		start = pile.Firstfaceup
	}
	if start < 0 || start >= len(pile.Cards) {
		return pileLabel(index) + " has no face-up cards."
	}
	cards := make([]string, 0, len(pile.Cards)-start)
	for _, card := range pile.Cards[start:] {
		if card.Faceup {
			cards = append(cards, spokenCardDescription(card))
		}
	}
	if len(cards) == 0 {
		return pileLabel(index) + " has no face-up cards."
	}
	return fmt.Sprintf("%s: %s.", pileLabel(index), strings.Join(cards, ", "))
}

// selectedDescription performs the selected description operation.
// It accepts parameters stacks []solitaire.Pile, index, count int.
// It returns string.
func selectedDescription(stacks []solitaire.Pile, index, count int) string {
	if index < 0 || index >= len(stacks) || len(stacks[index].Cards) == 0 {
		return "none"
	}
	pile := stacks[index]
	start := pile.Firstfaceup
	if count > 0 {
		start = len(pile.Cards) - count
	}
	if start < 0 {
		start = 0
	}
	descriptions := make([]string, 0, len(pile.Cards)-start)
	for _, card := range pile.Cards[start:] {
		descriptions = append(descriptions, cardDescription(card))
	}
	if len(descriptions) > 6 {
		descriptions = append(descriptions[:6], "...")
	}
	return fmt.Sprintf("%s (%d cards): %s", pileLabel(index), len(pile.Cards)-start, strings.Join(descriptions, " "))
}

// clearLine performs the clear line operation.
// It accepts parameters s tcell.Screen, y int, style tcell.Style.
// It returns no value.
func clearLine(s tcell.Screen, y int, style tcell.Style) {
	terminalui.ClearLine(s, y, style)
}

// putLine performs the put line operation.
// It accepts parameters s tcell.Screen, y int, style tcell.Style, text string.
// It returns no value.
func putLine(s tcell.Screen, y int, style tcell.Style, text string) {
	terminalui.PutLine(s, y, style, text)
}

// cardStyle performs the card style operation.
// It accepts parameters base tcell.Style, card generic.Card, selected, focused bool.
// It returns tcell.Style.
func cardStyle(base tcell.Style, card generic.Card, selected, focused bool) tcell.Style {
	return terminalui.CardStyle(base, card, selected, focused)
}

// putString performs the put string operation.
// It accepts parameters s tcell.Screen, x, y int, style tcell.Style, str string.
// It returns no value.
func putString(s tcell.Screen, x, y int, style tcell.Style, str string) {
	terminalui.PutString(s, x, y, style, str)
}

// makeBox performs the make box operation.
// It accepts parameters s tcell.Screen, title string, leftX, topY, rightX, botY int, style tcell.Style.
// It returns (box, error).
func makeBox(s tcell.Screen, title string, leftX, topY, rightX, botY int, style tcell.Style) (box, error) {
	uiBox, err := terminalui.MakeBox(s, title, leftX, topY, rightX, botY, style)
	if err != nil {
		return box{}, err
	}
	return box{title: uiBox.Title, leftX: uiBox.LeftX, topY: uiBox.TopY,
		rightX: uiBox.RightX, botY: uiBox.BotY, cardArea: uiBox.CardArea,
		style: uiBox.Style}, nil
}

// drawScreen performs the draw screen operation.
// It accepts parameters s tcell.Screen, style tcell.Style, variant int.
// It returns (screenLayout, error).
func drawScreen(s tcell.Screen, style tcell.Style, variant int) (screenLayout, error) {
	var layout screenLayout
	w, h := s.Size()
	if w < minimumScreenWidth || h < minimumScreenHeight {
		return layout, fmt.Errorf("screen size must be at least %d by %d", minimumScreenWidth, minimumScreenHeight)
	}
	compact := w < standardScreenWidth || h < standardScreenHeight
	center := w / 2
	title := fmt.Sprintf("Klondike %d variant", variant)
	putString(s, center-len(title)/2, 0, style, title)
	var err error
	layout.waste, err = makeBox(s, "Waste", 0, 2, 10, 4, style)
	if err != nil {
		return layout, err
	}
	previous := layout.waste
	for i := range layout.foundations {
		left := previous.rightX + 1
		if i == 0 {
			left++
		}
		layout.foundations[i], err = makeBox(s, "Ace", left, layout.waste.topY, left+6, layout.waste.topY+2, style)
		if err != nil {
			return layout, err
		}
		previous = layout.foundations[i]
	}
	tableauBottom := layout.foundations[1].botY + 16
	if compact {
		tableauBottom = h - 5
	}
	layout.tableau, err = makeBox(s, "Tableau", 0, layout.foundations[0].botY+2, 23, tableauBottom, style)
	if err != nil {
		return layout, err
	}
	if compact {
		return layout, nil
	}
	x := layout.tableau.rightX + 5
	y := layout.tableau.topY
	putString(s, (w-x)/2-3, y, style, "Moves:")
	y++
	instructions := []string{
		"Arrows/hjkl: move focus",
		"Enter: select or move",
		"Esc: clear selection",
		"Space: deal, M: auto-foundation",
		"?: help, Q: quit",
	}
	for _, instruction := range instructions {
		putString(s, x, y, style, instruction)
		y++
	}
	return layout, nil
}

// showCard performs the show card operation.
// It accepts parameters s tcell.Screen, x, y int, card generic.Card, style tcell.Style, marker string, selected, focused bool.
// It returns no value.
func showCard(s tcell.Screen, x, y int, card generic.Card, style tcell.Style, marker string, selected, focused bool) {
	terminalui.ShowCard(s, x, y, card, style, marker, selected, focused)
}

// focusPosition performs the focus position operation.
// It accepts parameters stacks []solitaire.Pile, layout screenLayout, focus int.
// It returns (int, int).
func focusPosition(stacks []solitaire.Pile, layout screenLayout, focus int) (int, int) {
	pile := stacks[focus]
	switch pile.Ptype {
	case solitaire.Tableau:
		maxRows := layout.tableau.botY - layout.tableau.topY - 1
		start := tableauVisibleStart(pile, maxRows)
		y := layout.tableau.topY + 1 + pile.Firstfaceup - start
		if y >= layout.tableau.botY {
			y = layout.tableau.botY - 1
		}
		if y < layout.tableau.topY+1 {
			y = layout.tableau.topY + 1
		}
		return layout.tableau.leftX + focus*3 + 1, y
	case solitaire.Waste:
		return layout.waste.cardArea - 1, layout.waste.topY + 1
	case solitaire.Foundation:
		area := layout.foundations[focus-firstFoundation]
		return area.cardArea - 1, area.topY + 1
	default:
		return 0, 0
	}
}

func tableauVisibleStart(pile solitaire.Pile, maxRows int) int {
	if maxRows <= 0 || len(pile.Cards) <= maxRows {
		return 0
	}
	start := len(pile.Cards) - maxRows
	if pile.Firstfaceup < start {
		start = pile.Firstfaceup
	}
	if start < 0 {
		return 0
	}
	return start
}

// showStacks performs the show stacks operation.
// It accepts parameters s tcell.Screen, stacks []solitaire.Pile, layout screenLayout, style tcell.Style, ui uiState.
// It returns no value.
func showStacks(s tcell.Screen, stacks []solitaire.Pile, layout screenLayout, style tcell.Style, ui uiState) {
	for i, pile := range stacks {
		focused := i == ui.focus
		selected := i == ui.selected
		switch pile.Ptype {
		case solitaire.Tableau:
			x := layout.tableau.leftX + i*3 + 1
			maxRows := layout.tableau.botY - layout.tableau.topY - 1
			if len(pile.Cards) == 0 {
				marker := " "
				if selected {
					marker = "*"
				} else if focused {
					marker = ">"
				}
				putString(s, x, layout.tableau.topY+1, style, marker+"--")
				continue
			}
			start := tableauVisibleStart(pile, maxRows)
			for k := start; k < len(pile.Cards); k++ {
				card := pile.Cards[k]
				row := k - start
				marker := " "
				if selected {
					marker = "*"
				} else if focused && k == pile.Firstfaceup {
					marker = ">"
				}
				showCard(s, x, layout.tableau.topY+row+1, card, style, marker, selected && (ui.count <= 0 || k >= len(pile.Cards)-ui.count), focused)
			}
		case solitaire.Waste:
			if len(pile.Cards) > 0 {
				card := pile.Cards[pile.Firstfaceup]
				marker := " "
				if selected {
					marker = "*"
				} else if focused {
					marker = ">"
				}
				showCard(s, layout.waste.cardArea-1, layout.waste.topY+1, card, style, marker, selected, focused)
			} else {
				marker := " "
				if selected {
					marker = "*"
				} else if focused {
					marker = ">"
				}
				putString(s, layout.waste.cardArea-1, layout.waste.topY+1, style, marker+"--")
			}
		case solitaire.Foundation:
			area := layout.foundations[i-firstFoundation]
			if len(pile.Cards) > 0 {
				card := pile.Cards[len(pile.Cards)-1]
				if foundation := foundationForSuit(card.Suit); foundation >= firstFoundation {
					marker := " "
					if selected {
						marker = "*"
					} else if focused {
						marker = ">"
					}
					showCard(s, area.cardArea-1, area.topY+1, card, style, marker, selected, focused)
				}
			} else {
				marker := " "
				if selected {
					marker = "*"
				} else if focused {
					marker = ">"
				}
				putString(s, area.cardArea-1, area.topY+1, style, marker+"--")
			}
		}
	}
}

// renderStatus performs the render status operation.
// It accepts parameters s tcell.Screen, g *game, ui uiState, style tcell.Style.
// It returns no value.
func renderStatus(s tcell.Screen, g *game, ui uiState, style tcell.Style) {
	_, h := s.Size()
	if ui.help {
		putLine(s, h-3, style, "HELP: Arrows/hjkl move focus. Enter selects or moves. Esc clears. Space deals. M auto-foundation.")
		putLine(s, h-2, style, "Legacy A-G/W shortcuts remain available. Digits choose a card count. N restarts. ? closes help.")
		putLine(s, h-1, style, "Q quits.")
		return
	}
	selected := selectedDescription(g.stacks, ui.selected, ui.count)
	putLine(s, h-3, style, fmt.Sprintf("Pass %02d | Waste %02d | Deck %02d", g.move.pass, len(g.stacks[wastePile].Cards), len(g.deck.Cards)-g.deck.LastDealt))
	putLine(s, h-2, style, fmt.Sprintf("FOCUS: %s | SELECTED: %s", pileLabel(ui.focus), selected))
	putLine(s, h-1, style, ui.message+" | Arrows/hjkl Move  Enter Select  Esc Clear  N New  ? Help  Q Quit")
}

// renderFrame performs the render frame operation.
// It accepts parameters s tcell.Screen, style tcell.Style, variant int, g *game, ui uiState.
// It returns (screenLayout, error).
func renderFrame(s tcell.Screen, style tcell.Style, variant int, g *game, ui uiState) (screenLayout, error) {
	s.Clear()
	layout, err := drawScreen(s, style, variant)
	if err != nil {
		return layout, err
	}
	showStacks(s, g.stacks, layout, style, ui)
	cursorX, cursorY := focusPosition(g.stacks, layout, ui.focus)
	s.ShowCursor(cursorX, cursorY)
	renderStatus(s, g, ui, style)
	s.Show()
	return layout, nil
}

// renderTooSmall performs the render too small operation.
// It accepts parameters s tcell.Screen, style tcell.Style, err error.
// It returns no value.
func renderTooSmall(s tcell.Screen, style tcell.Style, err error) {
	terminalui.RenderTooSmall(s, style, err)
}

// parseKey performs the parse key operation.
// It accepts parameters ev *tcell.EventKey, stacks []solitaire.Pile, cm move.
// It returns move.
func parseKey(ev *tcell.EventKey, stacks []solitaire.Pile, cm move) move {
	ret := move{from: -1, to: -1, pass: cm.pass}
	switch ev.Key() {
	case tcell.KeyEnter:
		if cm.from != -1 && len(stacks[cm.from].Cards) != 0 {
			ret.to = foundationForSuit(stacks[cm.from].Cards[len(stacks[cm.from].Cards)-1].Suit)
			if ret.to >= firstFoundation {
				ret.from = cm.from
				ret.count = 1
			}
		}
	case tcell.KeyRune:
		key := unicode.ToUpper(ev.Rune())
		switch key {
		case 'Q':
			ret.pass = 3
		case 'M':
			ret.autoFoundation = true
		case ' ':
			ret.deal = true
		case 'A', 'B', 'C', 'D', 'E', 'F', 'G':
			if cm.from == -1 {
				ret.from = int(key - 'A')
			} else {
				ret.from = cm.from
				ret.to = int(key - 'A')
			}
			ret.count = cm.count
		case 'W':
			ret.from = wastePile
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			ret.count = cm.count*10 + int(key-'0')
			if ret.count > 12 {
				ret.count = 0
			}
		}
	}
	return ret
}

// handleKey performs the handle key operation.
// It accepts parameters ev *tcell.EventKey.
// It returns no value.
func (g *game) handleKey(ev *tcell.EventKey) {
	g.apply(parseKey(ev, g.stacks, g.move))
}

// handleUIKey performs the handle uikey operation.
// It accepts parameters ev *tcell.EventKey, g *game, ui *uiState.
// It returns no value.
func handleUIKey(ev *tcell.EventKey, g *game, ui *uiState) {
	handleUIKeyWithVoice(ev, g, ui, nil)
}

func handleUIKeyWithVoice(ev *tcell.EventKey, g *game, ui *uiState, voice *voiceAnnouncer) {
	previousMessage := ui.message
	defer func() {
		if voice != nil && ui.message != previousMessage {
			speech := ui.message
			if strings.HasPrefix(speech, "Focus:") {
				speech += " " + focusedCardsSpeech(g, ui.focus)
			}
			if err := voice.announce(speech); err != nil {
				ui.message = fmt.Sprintf("Self-voicing error: %v", err)
			}
		}
	}()
	debugLogger.Printf("input key=%v rune=%q modifiers=%v focus=%s selected=%s", ev.Key(), ev.Rune(), ev.Modifiers(), pileLabel(ui.focus), pileLabel(ui.selected))
	if ui.confirm {
		switch ev.Key() {
		case tcell.KeyEscape:
			ui.confirm = false
			ui.message = "Quit cancelled."
		case tcell.KeyRune:
			if unicode.ToUpper(ev.Rune()) == 'Q' {
				ui.quit = true
			} else {
				ui.confirm = false
				ui.message = "Quit cancelled."
			}
		}
		return
	}
	switch ev.Key() {
	case tcell.KeyLeft, tcell.KeyUp:
		ui.moveFocus(-1)
		return
	case tcell.KeyRight, tcell.KeyDown:
		ui.moveFocus(1)
		return
	case tcell.KeyEscape:
		ui.selected = -1
		ui.count = 0
		ui.message = "Selection cleared."
		return
	case tcell.KeyEnter:
		if ui.selected < 0 {
			if ui.focus > wastePile || len(g.stacks[ui.focus].Cards) == 0 {
				ui.message = fmt.Sprintf("%s cannot be selected as a source.", pileLabel(ui.focus))
				return
			}
			ui.selected = ui.focus
			ui.message = fmt.Sprintf("Selected %s. Choose a destination.", pileLabel(ui.selected))
			return
		}
		if ui.selected == ui.focus {
			ui.selected = -1
			ui.count = 0
			ui.message = "Selection cleared."
			return
		}
		moved := g.apply(move{from: ui.selected, to: ui.focus, count: ui.count})
		if moved {
			ui.message = fmt.Sprintf("Moved cards from %s to %s.", pileLabel(ui.selected), pileLabel(ui.focus))
			ui.selected = -1
			ui.count = 0
		} else {
			ui.message = fmt.Sprintf("Invalid move from %s to %s.", pileLabel(ui.selected), pileLabel(ui.focus))
		}
		return
	case tcell.KeyRune:
		key := unicode.ToUpper(ev.Rune())
		switch key {
		case 'Q':
			ui.confirm = true
			ui.message = "Quit? Press Q again to quit or Esc to continue."
		case 'N':
			ui.restart = true
		case '?':
			ui.help = !ui.help
			if ui.help && voice != nil {
				if err := voice.announce(helpSpeech); err != nil {
					ui.message = fmt.Sprintf("Self-voicing error: %v", err)
				}
			}
		case ' ':
			if g.apply(move{deal: true}) {
				ui.message = "Dealt to the waste."
			}
		case 'M':
			g.apply(move{autoFoundation: true})
			ui.message = "Moved available cards to foundations."
		case 'H', 'K':
			ui.moveFocus(-1)
		case 'J', 'L':
			ui.moveFocus(1)
		case 'A', 'B', 'C', 'D', 'E', 'F', 'G':
			index := int(key - 'A')
			if ui.selected < 0 {
				ui.focus = index
				ui.message = fmt.Sprintf("Focus: %s.", pileLabel(index))
			} else {
				moved := g.apply(move{from: ui.selected, to: index, count: ui.count})
				if moved {
					ui.message = fmt.Sprintf("Moved cards from %s to %s.", pileLabel(ui.selected), pileLabel(index))
					ui.selected = -1
					ui.count = 0
				} else {
					ui.message = fmt.Sprintf("Invalid move from %s to %s.", pileLabel(ui.selected), pileLabel(index))
				}
			}

		case 'W':
			if ui.selected < 0 {
				ui.focus = wastePile
				ui.message = "Focus: Waste."
			} else {
				moved := g.apply(move{from: ui.selected, to: wastePile, count: ui.count})
				if moved {
					ui.message = fmt.Sprintf("Moved cards from %s to Waste.", pileLabel(ui.selected))
					ui.selected = -1
					ui.count = 0
				} else {
					ui.message = fmt.Sprintf("Invalid move from %s to Waste.", pileLabel(ui.selected))
				}
			}
		case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
			ui.count = ui.count*10 + int(key-'0')
			if ui.count > 12 {
				ui.count = 0
				ui.message = "Card count cleared."
			} else {
				ui.message = fmt.Sprintf("Selected card count: %d.", ui.count)
			}
		}
	}
}

// showEndScreen performs the show end screen operation.
// It accepts parameters s tcell.Screen, style tcell.Style, message string.
// It returns no value.
func showEndScreen(s tcell.Screen, style tcell.Style, message string) {
	s.Clear()
	_, h := s.Size()
	putLine(s, h/2-1, style, message)
	putLine(s, h/2+1, style, "Press Enter, Esc, or Q to return.")
	s.Show()
	for {
		ev := s.PollEvent()
		if key, ok := ev.(*tcell.EventKey); ok {
			switch key.Key() {
			case tcell.KeyEnter, tcell.KeyEscape:
				return
			case tcell.KeyRune:
				if unicode.ToUpper(key.Rune()) == 'Q' {
					return
				}
			}
		}
	}
}

// playGame performs the play game operation.
// It accepts parameters s tcell.Screen, style tcell.Style, variant int, layout screenLayout.
// It returns int.
func playGame(s tcell.Screen, style tcell.Style, variant int, layout screenLayout, voice *voiceAnnouncer) int {
	g := newGame(variant)
	ui := newUIState()
	if startupMessage := voice.startupMessage(); startupMessage != "" {
		ui.message = startupMessage
		debugLogger.Printf("%s", startupMessage)
	} else if voice != nil {
		if err := voice.announce(ui.message); err != nil {
			ui.message = fmt.Sprintf("Self-voicing error: %v", err)
		}
	}
	debugLogger.Printf("game started variant=%d waste-size=%d max-passes=%d", variant, g.config.wasteSize, g.config.maxPasses)
	for g.move.pass < g.config.maxPasses {
		var err error
		layout, err = renderFrame(s, style, variant, g, ui)
		if err != nil {
			debugLogger.Printf("render error: %v", err)
			renderTooSmall(s, style, err)
			if voice != nil {
				if speakErr := voice.announce(err.Error()); speakErr != nil {
					ui.message = fmt.Sprintf("Self-voicing error: %v", speakErr)
				}
			}
		}
		ev := s.PollEvent()
		switch ev := ev.(type) {
		case *tcell.EventKey:
			if ev.Key() == tcell.KeyCtrlL {
				s.Sync()
			} else {
				handleUIKeyWithVoice(ev, g, &ui, voice)
			}
		case *tcell.EventResize:
			width, height := s.Size()
			debugLogger.Printf("screen resized width=%d height=%d", width, height)
			s.Sync()
		}
		if ui.restart {
			debugLogger.Printf("new game requested")
			g = newGame(variant)
			ui = newUIState()
			if voice != nil {
				if err := voice.announce("New game started."); err != nil {
					ui.message = fmt.Sprintf("Self-voicing error: %v", err)
				}
			}
			continue
		}
		if ui.quit {
			debugLogger.Printf("game quit pass=%d", g.move.pass)
			if voice != nil {
				if err := voice.announce("Game ended."); err != nil {
					debugLogger.Printf("self-voicing error: %v", err)
				}
			}
			showEndScreen(s, style, "Game ended.")
			return g.move.pass
		}
		if gameWon(g) {
			debugLogger.Printf("game won")
			if voice != nil {
				if err := voice.announce("Congratulations, you won!"); err != nil {
					debugLogger.Printf("self-voicing error: %v", err)
				}
			}
			showEndScreen(s, style, "Congratulations, you won!")
			return -1
		}
	}
	debugLogger.Printf("game ended after max passes=%d", g.move.pass)
	if voice != nil {
		if err := voice.announce("No more passes remain."); err != nil {
			debugLogger.Printf("self-voicing error: %v", err)
		}
	}
	showEndScreen(s, style, "No more passes remain.")
	return g.move.pass
}

// main runs the Klondike terminal application.
// It accepts no input parameters.
// It returns no value.
func main() {
	options, err := parseCommandOptions(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	closeLog, err := configureLogging(options.logPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Unable to open log file: %v\n", err)
		os.Exit(1)
	}
	defer closeLog()
	var voice *voiceAnnouncer
	if options.voice {
		voice = newVoiceAnnouncer(options.voiceCommand)
		if voice.err != nil {
			debugLogger.Printf("self-voicing unavailable: %v", voice.err)
			fmt.Fprintf(os.Stderr, "Self-voicing unavailable: %v\n", voice.err)
		}
	}
	debugLogger.Printf("starting Klondike variant=%d log=%q voice=%t voice-command=%q", options.variant, options.logPath, options.voice, options.voiceCommand)
	tcell.SetEncodingFallback(tcell.EncodingFallbackASCII)
	s, e := tcell.NewScreen()
	if e != nil {
		debugLogger.Printf("screen creation failed: %v", e)
		fmt.Fprintf(os.Stderr, "%v\n", e)
		os.Exit(1)
	}
	if e = s.Init(); e != nil {
		debugLogger.Printf("screen initialization failed: %v", e)
		fmt.Fprintf(os.Stderr, "%v\n", e)
		os.Exit(1)
	}
	s.SetStyle(tcell.StyleDefault.
		Foreground(tcell.ColorBlack).
		Background(tcell.ColorWhite))
	s.Clear()
	s.HideCursor()
	layout, err := drawScreen(s, tcell.StyleDefault, options.variant)
	if err != nil {
		debugLogger.Printf("initial screen layout failed: %v", err)
		s.Fini()
		fmt.Println(err)
		os.Exit(1)
	}
	st := playGame(s, tcell.StyleDefault, options.variant, layout, voice)
	s.Fini()
	if st == -1 {
		debugLogger.Printf("process finished with win status")
		fmt.Println("Congratulations you won!")
	} else {
		debugLogger.Printf("process finished with status=%d", st)
		fmt.Println("You either quit or lost. Better luck next time.")
	}
}
