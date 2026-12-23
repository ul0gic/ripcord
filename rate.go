// Does:  Schedules the next request for a single sequential channel reader.
// Holds: A retry cannot shorten an existing route or global wait.
package main

import (
	"encoding/json"
	"io"
	"math"
	"net/http"
	"strconv"
	"time"
)

// Holds: Request time counts toward local spacing, while Discord's Reset-After starts at receipt.
func (c *DiscordClient) schedule(started time.Time, headers http.Header) {
	remaining, err := strconv.ParseUint(headers.Get("X-RateLimit-Remaining"), 10, 64)
	reset := delaySeconds(headers.Get("X-RateLimit-Reset-After"))
	if err != nil || reset == 0 {
		c.nextRequest = started.Add(time.Second / fallbackRequestsPerSecond)
		return
	}
	c.nextRequest = started.Add(time.Second / globalRequestsPerSecond)
	if remaining == 0 {
		c.waitAtLeast(reset)
	}
}

func (c *DiscordClient) waitAtLeast(delay time.Duration) {
	if end := time.Now().Add(delay); end.After(c.nextRequest) {
		c.nextRequest = end
	}
}

func retryAfter(headers http.Header, body io.Reader) time.Duration {
	delay := delaySeconds(headers.Get("Retry-After"))
	var payload struct {
		RetryAfter json.Number `json:"retry_after"`
	}
	if err := json.NewDecoder(body).Decode(&payload); err == nil {
		delay = max(delay, delaySeconds(string(payload.RetryAfter)))
	}
	if delay == 0 {
		return 3 * time.Second
	}
	return delay
}

func delaySeconds(value string) time.Duration {
	seconds, err := strconv.ParseFloat(value, 64)
	if err != nil || !(seconds > 0 && seconds < time.Duration(math.MaxInt64).Seconds()) {
		return 0
	}
	return time.Duration(math.Ceil(seconds * float64(time.Second)))
}
