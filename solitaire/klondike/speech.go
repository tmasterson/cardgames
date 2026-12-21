// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"fmt"

	"github.com/tmasterson/cardgames/terminalui"
)

const helpSpeech = "Available actions: move focus with arrows or H J K L, press Enter to select or move, Escape to clear selection, Space to deal, M to move available cards to foundations, N to restart, and Q to quit."

type voiceAnnouncer struct {
	speaker terminalui.Speaker
	err     error
}

func newVoiceAnnouncer(command string) *voiceAnnouncer {
	speaker, err := terminalui.NewCommandSpeaker(command)
	return &voiceAnnouncer{speaker: speaker, err: err}
}

func (v *voiceAnnouncer) enabled() bool {
	return v != nil && v.speaker != nil
}

func (v *voiceAnnouncer) startupMessage() string {
	if v == nil || v.err == nil {
		return ""
	}
	return fmt.Sprintf("Self-voicing unavailable: %v", v.err)
}

func (v *voiceAnnouncer) announce(text string) error {
	if v == nil || v.speaker == nil {
		return nil
	}
	if err := v.speaker.Speak(text); err != nil {
		v.err = err
		v.speaker = nil
		return err
	}
	return nil
}
