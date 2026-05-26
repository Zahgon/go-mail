// SPDX-FileCopyrightText: Copyright (c) The go-mail Authors
//
// SPDX-License-Identifier: MIT

package log

import (
	"io"
	"log/slog"
)

// JSONlog is the default structured JSON logger that satisfies the Logger interface
type JSONlog struct {
	level Level
	log   *slog.Logger
}

// NewJSON returns a new JSONlog type that satisfies the Logger interface
func NewJSON(output io.Writer, level Level) *JSONlog { _ = "STUB: not implemented"; return nil }

// logMessage is a helper function to handle different log levels and formats.
func logMessage(level Level, log *slog.Logger, logData Log, formatFunc func(string, ...interface{}) string) {
	_ = "STUB: not implemented"
	return
}

// Debugf logs a debug message via the structured JSON logger
func (l *JSONlog) Debugf(log Log) { _ = "STUB: not implemented"; return }

// Infof logs a info message via the structured JSON logger
func (l *JSONlog) Infof(log Log) { _ = "STUB: not implemented"; return }

// Warnf logs a warn message via the structured JSON logger
func (l *JSONlog) Warnf(log Log) { _ = "STUB: not implemented"; return }

// Errorf logs a warn message via the structured JSON logger
func (l *JSONlog) Errorf(log Log) { _ = "STUB: not implemented"; return }
