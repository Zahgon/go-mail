// SPDX-FileCopyrightText: The go-mail Authors
//
// SPDX-License-Identifier: MIT

package mail

// WriteToTempFile creates a temporary file and writes the Msg content to this file.
//
// This method generates a temporary file with a ".eml" extension, writes the Msg to it, and returns the
// filename of the created temporary file.
//
// Returns:
//   - A string representing the filename of the temporary file.
//   - An error if the file creation or writing process fails.
func (m *Msg) WriteToTempFile() (string, error) { _ = "STUB: not implemented"; return "", nil }
