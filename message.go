// Does:  Streams Discord messages into the selected history in newest-first order.
// Holds: A page advances the cursor and visible result length only after the entire response validates.
package main

import (
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strconv"
	"strings"
)

type history struct {
	messages []Message
	scanned  int
	before   uint64
}

func (h history) readPage(r io.Reader, opts *scrapeOptions) (history, error) {
	dec := json.NewDecoder(r)
	start, err := dec.Token()
	if err != nil {
		return history{}, err
	}
	if start != json.Delim('[') {
		return history{}, errors.New("expected a Discord message array")
	}
	var lastID string
	var done bool
	var raw apiMessage
	for count := 0; dec.More(); count++ {
		if count == maxBatchSize {
			return history{}, errors.New("received more messages than requested")
		}
		// Why: Go encoding/json leaves fields absent from the next object unchanged.
		raw = apiMessage{}
		if err := dec.Decode(&raw); err != nil {
			return history{}, err
		}
		if done {
			continue
		}
		lastID = raw.ID
		done, err = h.selectMessage(&raw, opts)
		if err != nil {
			return history{}, err
		}
	}
	return h.finishPage(dec, lastID, done)
}

// Does:  Counts messages inside the window and reports when the newest matching set is complete.
func (h *history) selectMessage(raw *apiMessage, opts *scrapeOptions) (bool, error) {
	if raw.Timestamp.IsZero() || raw.ID == "" {
		return false, errors.New("missing message timestamp or ID")
	}
	if opts.Since != nil && raw.Timestamp.Before(*opts.Since) {
		return true, nil
	}
	if opts.Until != nil && raw.Timestamp.After(*opts.Until) {
		return false, nil
	}
	h.scanned++
	if raw.matches(opts) {
		if raw.Author.ID == "" || raw.Author.Username == "" {
			return false, errors.New("missing author identity")
		}
		h.messages = append(h.messages, Message{
			ID:        raw.ID,
			UserID:    raw.Author.ID,
			Username:  raw.Author.Username,
			Content:   raw.Content,
			Timestamp: raw.Timestamp.UTC(),
		})
		return len(h.messages) == opts.Limit, nil
	}
	return false, nil
}

func (h history) finishPage(dec *json.Decoder, lastID string, done bool) (history, error) {
	if _, err := dec.Token(); err != nil {
		return history{}, err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		if err != nil {
			return history{}, err
		}
		return history{}, errors.New("unexpected data after Discord page")
	}
	if done || lastID == "" {
		h.before = 0
		return h, nil
	}
	next, err := strconv.ParseUint(lastID, 10, 64)
	if err != nil || next == 0 || (h.before != 0 && next >= h.before) {
		return history{}, errors.New("invalid Discord pagination cursor")
	}
	h.before = next
	return h, nil
}

func (raw *apiMessage) matches(opts *scrapeOptions) bool {
	if raw.Author.Bot {
		return false
	}
	users := opts.Users
	if len(users) > 0 && !slices.Contains(users, raw.Author.ID) &&
		!slices.Contains(users, strings.ToLower(raw.Author.Username)) &&
		!slices.Contains(users, strings.ToLower(raw.Author.GlobalName)) &&
		!slices.Contains(users, strings.ToLower(raw.Author.DisplayName)) {
		return false
	}
	if strings.TrimSpace(raw.Content) == "" {
		return false
	}
	if len(opts.Keywords) == 0 {
		return true
	}
	text := strings.ToLower(raw.Content)
	for _, kw := range opts.Keywords {
		if strings.Contains(text, kw) {
			return true
		}
	}
	return false
}
