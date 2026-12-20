// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
//
// This version allows a user to play the game klondike
// It uses the ncurses tcell created by Garrett D'Amore which can be gotten by
// go get -u github.com/gdamore/tcell
//
// This is the 3 pass version of klondike in which you can go through the deck 3 times.
package main

import (
	"errors"
	"flag"
	"fmt"
	//"log"
	"os"
	"strings"
	"unicode"

	"github.com/gdamore/tcell"
	"github.com/mattn/go-runewidth"
	"github.com/tmasterson/cardgames/solitaire"
)

// Box defines the coordinates of a box and the area where cards will
// be printed on the single card groups i.e waste and aces.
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

// Print a string in a given area of the screen in a given style
// s: The screen variable
// x, y: Cooridinates of the left end of the string.
// style: The string style.
// str: The string to be printed.
func putString(s tcell.Screen, x, y int, style tcell.Style, str string) {
	for _, c := range str {
		w := runewidth.RuneWidth(c)
		s.SetContent(x, y, c, nil, style)
		x += w
	}
}

// Makebox draws a box on the screen.
// s: The screen variable
// title: A string that defines a title for the box.  Can be blank or null
// leftX, topY, rightX, botY: The coordinates for the corners of the box
// style: The style for the box
//
// If this were to be made more generic it should be set so that you can do it without borders.
func makeBox(s tcell.Screen, title string, leftX, topY, rightX, botY int, style tcell.Style) (box, error) {
	center := (rightX - leftX) / 2
	var b box
	if len(title) > rightX-leftX-2 {
		return b, fmt.Errorf("title length %d must not exceed right-left-2 %d", len(title), rightX-leftX-2)
	}
	b.title = title
	b.leftX = leftX
	b.topY = topY
	b.rightX = rightX
	b.botY = botY
	b.cardArea = b.leftX + center - 1
	b.style = style
	// draw the box
	for col := b.leftX; col <= b.rightX; col++ {
		s.SetContent(col, b.topY, tcell.RuneHLine, nil, b.style)
		s.SetContent(col, b.botY, tcell.RuneHLine, nil, b.style)
	}
	for row := b.topY; row <= b.botY; row++ {
		s.SetContent(b.leftX, row, tcell.RuneVLine, nil, b.style)
		s.SetContent(b.rightX, row, tcell.RuneVLine, nil, b.style)
	}
	s.SetContent(b.leftX, b.topY, tcell.RuneULCorner, nil, style)
	s.SetContent(b.leftX, b.botY, tcell.RuneLLCorner, nil, style)
	s.SetContent(b.rightX, b.topY, tcell.RuneURCorner, nil, style)
	s.SetContent(b.rightX, b.botY, tcell.RuneLRCorner, nil, style)
	titlepos := b.leftX + center - len(title)/2
	if titlepos == b.leftX {
		titlepos++
	}
	putString(s, titlepos, b.topY, style, title)
	return b, nil
}

// DrawScreen draws the screen putting all the boxes in place
// s: The screen variable
// style: The style for the screen
//
// Returns: Returns an error if one occurs otherwise nil
func drawScreen(s tcell.Screen, style tcell.Style, variant int) (screenLayout, error) {
	var layout screenLayout
	w, h := s.Size()
	if w < 80 || h < 25 {
		return layout, errors.New("Screen size must be at least 80 by 25")
	}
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
	layout.tableau, err = makeBox(s, "Tableau", 0, layout.foundations[0].botY+2, 23, layout.foundations[1].botY+16, style)
	if err != nil {
		return layout, err
	}
	x := layout.tableau.rightX + 5
	y := layout.tableau.topY
	putString(s, (w-x)/2-3, y, style, "Moves:")
	y++
	instructions := []string{
		"All moves are a two character instruction.",
		"AG will move from stack 1 to stack 7.",
		"wA will move from waste to stack 1.",
		"w<Enter will move from waste to an ace stack.",
		"A<enter will move from stack 1 to an ace stack.",
	}
	for _, instruction := range instructions {
		putString(s, x, y, style, instruction)
		y++
	}
	return layout, nil
}

// ShowStack prints the face up cards in each stack
// s: Screen variable
// stacks: A slice containing all the stacks or Piles of cards
// style: The style for the cards
func showStacks(s tcell.Screen, stacks []solitaire.Pile, layout screenLayout, style tcell.Style) {
	for i, pile := range stacks {
		switch pile.Ptype {
		case solitaire.Tableau:
			k := 1
			for _, card := range pile.Cards {
				if card.Faceup {
					putString(s, layout.tableau.leftX+i*3+2, layout.tableau.topY+k, style, card.Rank+card.Suit)
					k++
				}
			}
			for layout.tableau.topY+k < layout.tableau.botY-1 {
				putString(s, layout.tableau.leftX+i*3+2, layout.tableau.topY+k, style, "  ")
				k++
			}
		case solitaire.Waste:
			if len(pile.Cards) > 0 {
				card := pile.Cards[pile.Firstfaceup]
				putString(s, layout.waste.cardArea, layout.waste.topY+1, style, card.Rank+card.Suit)
			} else {
				putString(s, layout.waste.cardArea, layout.waste.topY+1, style, "  ")
			}
		case solitaire.Foundation:
			if len(pile.Cards) > 0 {
				card := pile.Cards[len(pile.Cards)-1]
				if foundation := foundationForSuit(card.Suit); foundation >= firstFoundation {
					area := layout.foundations[foundation-firstFoundation]
					putString(s, area.cardArea, area.topY+1, style, card.Rank+card.Suit)
				}
			}
		}
	}
}

// parseKey translates a key event into a move action.
//
// stacks is used to determine the destination foundation for Enter.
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

func (g *game) handleKey(ev *tcell.EventKey) {
	g.apply(parseKey(ev, g.stacks, g.move))
}

// PlayGame is the main function that handles all aspects of the game.
//
// s: Screnn variable.
// style: The style for the screen.
func playGame(s tcell.Screen, style tcell.Style, variant int, layout screenLayout) int {
	g := newGame(variant)
	w, h := s.Size()
	putString(s, 0, h-1, style, strings.Repeat(" ", w-1))
	s.Show()
	for g.move.pass < g.config.maxPasses {
		showStacks(s, g.stacks, layout, style)
		putString(s, 0, h-1, style, fmt.Sprintf("Pass# %02d, Waste# %02d, Deck# %02d", g.move.pass, len(g.stacks[wastePile].Cards), len(g.deck.Cards)-g.deck.LastDealt))
		s.Show()
		ev := s.PollEvent()
		switch ev := ev.(type) {
		case *tcell.EventKey:
			if ev.Key() == tcell.KeyCtrlL {
				s.Sync()
			} else {
				g.handleKey(ev)
			}
		}
		total := 0
		for i := firstFoundation; i < firstFoundation+foundationCount; i++ {
			total += len(g.stacks[i].Cards)
		}
		if total == 52 { // if all cards are in aces stacks we are done
			return -1
		}
	}
	return g.move.pass
}

func main() {
	//if err != nil {
	//		log.Fatal("Error opening error log.\n")
	//}
	//defer f.Close()
	numptr := flag.Int("v", 3, "Variant of klondike 1 or 3")
	flag.Parse()
	variant := *numptr
	if variant != 1 && variant != 3 {
		fmt.Fprintf(os.Stderr, "Variant must be 1 or 3\n")
		os.Exit(1)
	}
	tcell.SetEncodingFallback(tcell.EncodingFallbackASCII)
	s, e := tcell.NewScreen()
	if e != nil {
		fmt.Fprintf(os.Stderr, "%v\n", e)
		os.Exit(1)
	}
	if e = s.Init(); e != nil {
		fmt.Fprintf(os.Stderr, "%v\n", e)
		os.Exit(1)
	}
	s.SetStyle(tcell.StyleDefault.
		Foreground(tcell.ColorBlack).
		Background(tcell.ColorWhite))
	s.Clear()
	s.HideCursor()
	layout, err := drawScreen(s, tcell.StyleDefault, variant)
	if err != nil {
		s.Fini()
		fmt.Println(err)
		os.Exit(1)
	}
	st := playGame(s, tcell.StyleDefault, variant, layout)
	s.Fini()
	if st == -1 {
		fmt.Println("Congratulations you won!")
	} else {
		fmt.Println("You either quit or lost. Better luck next time.")
	}
}
