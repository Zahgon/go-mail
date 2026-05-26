// SPDX-FileCopyrightText: The go-mail Authors
//
// SPDX-License-Identifier: MIT

package mail

// Reader is a type that implements the io.Reader interface for a Msg.
//
// This struct represents a reader that reads from a byte slice buffer. It keeps track of the
// current read position (offset) and any initialization error. The buffer holds the data to be
// read from the message.
type Reader struct {
	buffer []byte // contents are the bytes buffer[offset : len(buffer)]
	offset int    // read at &buffer[offset], write at &buffer[len(buffer)]
	err    error  // initialization error
}

// Error returns an error if the Reader err field is not nil.
//
// This function checks the Reader's err field and returns it if it is not nil. If no error
// occurred during initialization, it returns nil.
//
// Returns:
//   - The error stored in the err field, or nil if no error is present.
func (r *Reader) Error() error {
	_ = "STUB: not implemented"

	// Read reads the content of the Msg buffer into the provided payload to satisfy the io.Reader interface.
	//
	// This function reads data from the Reader's buffer into the provided byte slice (payload).
	// It checks for errors or an empty buffer and resets the Reader if necessary. If no data is available,
	// it returns io.EOF. Otherwise, it copies the content from the buffer into the payload and updates
	// the read offset.
	//
	// Parameters:
	//   - payload: A byte slice where the data will be copied.
	//
	// Returns:
	//   - n: The number of bytes copied into the payload.
	//   - err: An error if any issues occurred during the read operation or io.EOF if the buffer is empty.
	return nil
}

func (r *Reader) Read(payload []byte) (n int, err error) { _ = "STUB: not implemented"; return 0, nil }

// Reset resets the Reader buffer to be empty, but it retains the underlying storage for future use.
//
// This function clears the Reader's buffer by setting its length to 0 and resets the read offset
// to the beginning. The underlying storage is retained, allowing future writes to reuse the buffer.
func (r *Reader) Reset() { _ = "STUB: not implemented"; return }

// empty reports whether the unread portion of the Reader buffer is empty.
//
// This function checks if the unread portion of the Reader's buffer is empty by comparing
// the length of the buffer to the current read offset.
//
// Returns:
//   - true if the unread portion is empty, false otherwise.
func (r *Reader) empty() bool { _ = "STUB: not implemented"; return false }
