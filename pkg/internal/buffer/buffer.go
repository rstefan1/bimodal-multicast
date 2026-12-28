/*
Copyright 2024 Robert Andrei STEFAN

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package buffer

import (
	"errors"
	"math"
	"reflect"
	"sync"
)

var (
	errIndexOutOfRange = errors.New("index out of range")
	errTooOldElement   = errors.New("element is too old and buffer is full")
)

// Buffer is the buffer with messages.
type Buffer struct {
	Elements []Element     `json:"elements"`
	Len      int           `json:"len"` // Length of the Buffer. When the buffer is full, oldest element will be removed.
	Mux      *sync.RWMutex `json:"mux"`
}

// NewBuffer creates new buffer.
func NewBuffer(size int) *Buffer {
	return &Buffer{
		Elements: make([]Element, size),
		Len:      0,
		Mux:      &sync.RWMutex{},
	}
}

// contains returns a boolean representing if given element already exists in buffer or not
// and an int representing element position in buffer.
func (buf *Buffer) contains(el Element) (bool, int) {
	for i := range buf.Len {
		if buf.Elements[i].ID == el.ID {
			return true, i
		}
	}

	return false, -1
}

// elementPosition gets the element position in buffer.
func (buf *Buffer) elementPosition(el Element) (int, error) {
	for i := range buf.Len {
		if el.Timestamp.String() >= buf.Elements[i].Timestamp.String() {
			return i, nil
		}
	}

	if buf.Len < len(buf.Elements) {
		return buf.Len, nil
	}

	return -1, errTooOldElement
}

// shiftElements shifts elements from given index to right.
func (buf *Buffer) shiftElements(index int) error {
	if index < 0 || index >= len(buf.Elements) {
		return errIndexOutOfRange
	}

	lastElPos := buf.Len

	if buf.Len == len(buf.Elements) {
		lastElPos--
	}

	for i := lastElPos; i > index; i-- {
		buf.Elements[i] = buf.Elements[i-1]
	}

	return nil
}

// Add adds the given element in buffer.
// When the buffer is full, oldest element will be removed.
func (buf *Buffer) Add(el Element) error {
	buf.Mux.Lock()
	defer buf.Mux.Unlock()

	if e, _ := buf.contains(el); e {
		return nil
	}

	pos, err := buf.elementPosition(el)
	if err != nil {
		return err
	}

	if err := buf.shiftElements(pos); err != nil {
		return err
	}

	buf.Elements[pos] = el
	// when the buffer is full, the oldest element was dropped, so the length doesn't change
	buf.Len = min(buf.Len+1, len(buf.Elements))

	return nil
}

// Digest returns a slice with elements ids.
func (buf *Buffer) Digest() []string {
	buf.Mux.RLock()
	defer buf.Mux.RUnlock()

	d := make([]string, buf.Len)

	for i := range buf.Len {
		d[i] = buf.Elements[i].ID
	}

	return d
}

// IncrementGossipCount increments gossip count for each elements from buffer.
func (buf *Buffer) IncrementGossipCount() {
	buf.Mux.Lock()
	defer buf.Mux.Unlock()

	for i := range buf.Len {
		if buf.Elements[i].GossipCount == math.MaxInt64 {
			buf.Elements[i].GossipCount = int64(0)

			continue
		}

		buf.Elements[i].GossipCount++
	}
}

// Messages returns a slice with messages for each element in buffer.
// If withInternals parameter is false, Messages returns only user (not internal) messages.
func (buf *Buffer) Messages(withInternals bool) []any {
	buf.Mux.RLock()
	defer buf.Mux.RUnlock()

	msgs := []any{}

	for i := range buf.Len {
		if !withInternals && buf.Elements[i].Internal {
			continue // don't add internal messages if `withInternal` param si false
		}

		msgs = append(msgs, buf.Elements[i].Msg)
	}

	return msgs
}

// Length returns number of elements in buffer.
func (buf *Buffer) Length() int {
	buf.Mux.RLock()
	defer buf.Mux.RUnlock()

	l := buf.Len

	return l
}

// ElementsFromIDs returns a slice with elements from given IDs list.
func (buf *Buffer) ElementsFromIDs(digest []string) []Element {
	buf.Mux.RLock()
	defer buf.Mux.RUnlock()

	el := []Element{}

	for i := range buf.Len {
		if ContainsString(digest, buf.Elements[i].ID) {
			el = append(el, buf.Elements[i])
		}
	}

	return el
}

// HasNewer tells whether buffer has a newer internal element with the same message.
func (buf *Buffer) HasNewer(el Element) bool {
	buf.Mux.RLock()
	defer buf.Mux.RUnlock()

	for _, e := range buf.Elements[:buf.Len] {
		if e.Internal && e.Timestamp.After(el.Timestamp) && reflect.DeepEqual(e.Msg, el.Msg) {
			return true
		}
	}

	return false
}
