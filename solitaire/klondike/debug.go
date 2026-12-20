// Copyright (C) 2026 Tom Masterson
// SPDX-License-Identifier: GPL-3.0-only
package main

import (
	"io"
	"log"
	"os"
)

var debugLogger = log.New(io.Discard, "cardgames: ", log.Ldate|log.Ltime|log.Lmicroseconds)

// configureLogging performs the configure logging operation.
// It accepts parameters path string.
// It returns (func() error, error).
func configureLogging(path string) (func() error, error) {
	if path == "" {
		return func() error { return nil }, nil
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
	if err != nil {
		return nil, err
	}
	debugLogger.SetOutput(file)
	return func() error {
		debugLogger.SetOutput(io.Discard)
		return file.Close()
	}, nil
}
