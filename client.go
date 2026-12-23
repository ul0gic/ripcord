// Does:  Pages backward through Discord history and paces requests.
// Holds: Each page advances the cursor or ends the scrape, including bot-only pages.
package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type DiscordClient struct {
	token         string
	httpClient    *http.Client
	nextRequest   time.Time
	requests      int
	rateLimitHits int
}

func NewDiscordClient(token string) *DiscordClient {
	return &DiscordClient{token: token, httpClient: &http.Client{Timeout: 15 * time.Second}}
}

const discordEpochMS = 1420070400000

// Why: Discord Snowflakes in Pagination uses an exclusive cursor and 22 bits below the millisecond.
func initialCursor(until *time.Time) uint64 {
	if until == nil {
		return 0
	}
	next := until.UnixMilli() - discordEpochMS + 1
	if next <= 0 || next >= 1<<42 {
		return 0
	}
	return uint64(next) << 22
}

func (c *DiscordClient) ScrapeChannel(opts *scrapeOptions) (history, error) {
	h := history{messages: []Message{}, before: initialCursor(opts.Until)}
	if opts.Until != nil && opts.Until.UnixMilli() < discordEpochMS {
		return h, nil
	}
	for {
		next, err := c.fetchPage(opts, h)
		if err != nil {
			return history{}, err
		}
		h = next
		if h.before == 0 {
			return h, nil
		}
		if !opts.Quiet {
			fmt.Printf("pulled %d messages so far\n", len(h.messages))
		}
	}
}

var retryDelays = [...]time.Duration{500 * time.Millisecond, 2 * time.Second, 4 * time.Second, 8 * time.Second}

func (c *DiscordClient) fetchPage(opts *scrapeOptions, h history) (history, error) {
	params := url.Values{}
	params.Set("limit", strconv.Itoa(maxBatchSize))
	if h.before != 0 {
		params.Set("before", strconv.FormatUint(h.before, 10))
	}
	endpoint := fmt.Sprintf("%s/channels/%s/messages?%s", apiBase, opts.ChannelID, params.Encode())
	req, err := http.NewRequest(http.MethodGet, endpoint, http.NoBody)
	if err != nil {
		return history{}, err
	}
	req.Header.Set("Authorization", c.token)
	req.Header.Set("User-Agent", userAgent)
	for attempt := 0; ; attempt++ {
		time.Sleep(time.Until(c.nextRequest))
		c.requests++
		started := time.Now()
		resp, err := c.httpClient.Do(req)
		var next history
		retry := true
		if err == nil {
			c.schedule(started, resp.Header)
			next, retry, err = c.receive(resp, opts, h)
		}
		if !retry || attempt == len(retryDelays) {
			return next, err
		}
		if resp == nil || resp.StatusCode != http.StatusTooManyRequests {
			c.waitAtLeast(retryDelays[attempt])
		}
	}
}

func (c *DiscordClient) receive(resp *http.Response, opts *scrapeOptions, h history) (next history, retry bool, err error) {
	body := &io.LimitedReader{R: resp.Body, N: maxPageBytes + 1}
	switch resp.StatusCode {
	case http.StatusOK:
		next, err = h.readPage(body, opts)
		var networkErr net.Error
		retry = errors.Is(err, io.ErrUnexpectedEOF) || errors.As(err, &networkErr)
	case http.StatusTooManyRequests:
		c.rateLimitHits++
		c.waitAtLeast(retryAfter(resp.Header, body))
		retry = true
		_, err = io.Copy(io.Discard, body)
		err = errors.Join(errors.New("rate limited by Discord"), err)
	default:
		_, err = io.Copy(io.Discard, body)
		err = errors.Join(fmt.Errorf("discord api returned %d", resp.StatusCode), err)
		retry = resp.StatusCode >= 500
	}
	if closeErr := resp.Body.Close(); closeErr != nil {
		retry = retry || err == nil
		err = errors.Join(err, closeErr)
	}
	if body.N == 0 {
		return history{}, false, errors.Join(errors.New("response exceeds Discord page byte limit"), err)
	}
	return next, retry, err
}
