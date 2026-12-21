// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
package terminalui

import (
	"fmt"
	"os/exec"
	"strings"
)

// Speaker produces spoken text for an interactive terminal application.
type Speaker interface {
	Speak(text string) error
}

// CommandSpeaker uses an installed command-line speech synthesizer.
type CommandSpeaker struct {
	command string
}

// NewCommandSpeaker creates a speaker backed by command. The command must be
// available on PATH and accept the text to speak as its final argument.
func NewCommandSpeaker(command string) (*CommandSpeaker, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return nil, fmt.Errorf("speech command must not be empty")
	}
	path, err := exec.LookPath(command)
	if err != nil {
		return nil, fmt.Errorf("speech command %q is unavailable: %w", command, err)
	}
	return &CommandSpeaker{command: path}, nil
}

// Speak sends text to the configured speech command.
func (s *CommandSpeaker) Speak(text string) error {
	if strings.TrimSpace(text) == "" {
		return nil
	}
	if err := exec.Command(s.command, text).Run(); err != nil {
		return fmt.Errorf("speech command %q failed: %w", s.command, err)
	}
	return nil
}
