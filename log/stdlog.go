// SPDX-FileCopyrightText: Copyright (c) The go-mail Authors
//
// SPDX-License-Identifier: MIT

package log

import (
	"io"
	"log"
)

// Stdlog is the default logger that satisfies the Logger interface
type Stdlog struct {
	level Level
	err   *log.Logger
	warn  *log.Logger
	info  *log.Logger
	debug *log.Logger
}

// CallDepth is the call depth value for the log.Logger's Output method
// This defaults to 2 and is only here for better readablity of the code
const CallDepth = 2

// New returns a new Stdlog type that satisfies the Logger interface
func New(output io.Writer, level Level) *Stdlog { _ = "STUB: not implemented"; return nil }

// logStdMessage is a helper function to handle different log levels and formats for Stdlog.
func logStdMessage(logger *log.Logger, logData Log, callDepth int) {
	_ = "STUB: not implemented"
	return
}

// Debugf performs a Printf() on the debug logger
func (l *Stdlog) Debugf(log Log) { _ = "STUB: not implemented"; return }

// Infof performs a Printf() on the info logger
func (l *Stdlog) Infof(log Log) { _ = "STUB: not implemented"; return }

// Warnf performs a Printf() on the warn logger
func (l *Stdlog) Warnf(log Log) { _ = "STUB: not implemented"; return }

// Errorf performs a Printf() on the error logger
func (l *Stdlog) Errorf(log Log) { _ = "STUB: not implemented"; return }
