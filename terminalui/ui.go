// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only

// Package terminalui contains terminal helpers shared by card games.
package terminalui

import (
	"fmt"
	"strings"

	"github.com/gdamore/tcell"
	"github.com/mattn/go-runewidth"
	"github.com/tmasterson/cardgames/generic"
)

// Box describes a titled rectangular terminal area.
type Box struct {
	Title                     string
	LeftX, RightX, TopY, BotY int
	CardArea                  int
	Style                     tcell.Style
}

// State is reusable focus and selection state for terminal game interfaces.
type State struct {
	Focus    int
	Selected int
	Count    int
	Message  string
	Help     bool
	Confirm  bool
	Restart  bool
	Quit     bool
}

// NewState creates state.
// It accepts parameters message string.
// It returns State.
func NewState(message string) State {
	return State{Focus: 0, Selected: -1, Message: message}
}

// MoveFocus moves cards or focus as described by MoveFocus.
// It accepts parameters focus, step int, order []int, label func(int) string.
// It returns (int, string).
func MoveFocus(focus, step int, order []int, label func(int) string) (int, string) {
	if len(order) == 0 {
		return focus, ""
	}
	position := 0
	for i, index := range order {
		if index == focus {
			position = i
			break
		}
	}
	position = (position + step + len(order)) % len(order)
	focus = order[position]
	return focus, fmt.Sprintf("Focus: %s.", label(focus))
}

// PutString renders or displays data as described by PutString.
// It accepts parameters s tcell.Screen, x, y int, style tcell.Style, str string.
// It returns no value.
func PutString(s tcell.Screen, x, y int, style tcell.Style, str string) {
	for _, c := range str {
		s.SetContent(x, y, c, nil, style)
		x += runewidth.RuneWidth(c)
	}
}

// ClearLine renders or displays data as described by ClearLine.
// It accepts parameters s tcell.Screen, y int, style tcell.Style.
// It returns no value.
func ClearLine(s tcell.Screen, y int, style tcell.Style) {
	w, _ := s.Size()
	PutString(s, 0, y, style, strings.Repeat(" ", w))
}

// PutLine renders or displays data as described by PutLine.
// It accepts parameters s tcell.Screen, y int, style tcell.Style, text string.
// It returns no value.
func PutLine(s tcell.Screen, y int, style tcell.Style, text string) {
	ClearLine(s, y, style)
	w, _ := s.Size()
	if runewidth.StringWidth(text) > w {
		text = string([]rune(text)[:w])
	}
	PutString(s, 0, y, style, text)
}

// MakeBox creates  box.
// It accepts parameters s tcell.Screen, title string, leftX, topY, rightX, botY int, style tcell.Style.
// It returns (Box, error).
func MakeBox(s tcell.Screen, title string, leftX, topY, rightX, botY int, style tcell.Style) (Box, error) {
	center := (rightX - leftX) / 2
	var b Box
	if len(title) > rightX-leftX-2 {
		return b, fmt.Errorf("title length %d must not exceed right-left-2 %d", len(title), rightX-leftX-2)
	}
	b = Box{Title: title, LeftX: leftX, TopY: topY, RightX: rightX, BotY: botY,
		CardArea: leftX + center - 1, Style: style}
	for col := leftX; col <= rightX; col++ {
		s.SetContent(col, topY, tcell.RuneHLine, nil, style)
		s.SetContent(col, botY, tcell.RuneHLine, nil, style)
	}
	for row := topY; row <= botY; row++ {
		s.SetContent(leftX, row, tcell.RuneVLine, nil, style)
		s.SetContent(rightX, row, tcell.RuneVLine, nil, style)
	}
	s.SetContent(leftX, topY, tcell.RuneULCorner, nil, style)
	s.SetContent(leftX, botY, tcell.RuneLLCorner, nil, style)
	s.SetContent(rightX, topY, tcell.RuneURCorner, nil, style)
	s.SetContent(rightX, botY, tcell.RuneLRCorner, nil, style)
	titlepos := leftX + center - len(title)/2
	if titlepos == leftX {
		titlepos++
	}
	PutString(s, titlepos, topY, style, title)
	return b, nil
}

// CardStyle performs the card style operation.
// It accepts parameters base tcell.Style, card generic.Card, selected, focused bool.
// It returns tcell.Style.
func CardStyle(base tcell.Style, card generic.Card, selected, focused bool) tcell.Style {
	style := base
	if card.Color == "red" || card.Color == "Red" {
		style = style.Foreground(tcell.ColorRed)
	} else {
		style = style.Foreground(tcell.ColorBlack)
	}
	if selected {
		style = style.Reverse(true).Bold(true)
	} else if focused {
		style = style.Underline(true)
	}
	return style
}

// ShowCard renders or displays data as described by ShowCard.
// It accepts parameters s tcell.Screen, x, y int, card generic.Card, style tcell.Style, marker string, selected, focused bool.
// It returns no value.
func ShowCard(s tcell.Screen, x, y int, card generic.Card, style tcell.Style, marker string, selected, focused bool) {
	PutString(s, x, y, style, marker)
	text := "##"
	if card.Faceup {
		text = card.Rank + card.Suit
	}
	PutString(s, x+1, y, CardStyle(style, card, selected, focused), text)
}

// RenderTooSmall renders or displays data as described by RenderTooSmall.
// It accepts parameters s tcell.Screen, style tcell.Style, err error.
// It returns no value.
func RenderTooSmall(s tcell.Screen, style tcell.Style, err error) {
	s.Clear()
	s.HideCursor()
	_, h := s.Size()
	PutLine(s, h/2, style, err.Error())
	s.Show()
}
