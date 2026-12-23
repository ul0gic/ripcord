// Does:  Routes commands and assembles the export.
// Holds: Both formats receive the same chronological selection.
package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "set-token" {
		var token string
		if len(os.Args) >= 3 {
			token = strings.TrimSpace(os.Args[2])
		}
		if token == "" {
			fmt.Fprintln(os.Stderr, "usage: ripcord set-token <discord_token>")
			os.Exit(1)
		}
		path, err := writeDiscordEnvFile(token)
		if err != nil {
			fmt.Fprintln(os.Stderr, "failed to set token:", err)
			os.Exit(1)
		}
		fmt.Printf("✅ Token stored in %s\n", path)
		return
	}

	cfg, err := parseConfig()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	client := NewDiscordClient(cfg.Token)
	selected, err := client.ScrapeChannel(&cfg.Options)
	if err != nil {
		fmt.Fprintln(os.Stderr, "scrape failed:", err)
		os.Exit(1)
	}

	messages := selected.messages
	if len(messages) == 0 && !cfg.Options.Quiet {
		fmt.Println("no messages matched the provided filters")
	}

	slices.Reverse(messages)

	export := Export{
		ChannelID:    cfg.Options.ChannelID,
		ExportedAt:   time.Now().UTC(),
		MessageCount: len(messages),
		Messages:     messages,
	}

	outputs, err := writeOutputs(&export, cfg)
	if err != nil {
		fmt.Fprintln(os.Stderr, "write failed:", err)
		os.Exit(1)
	}

	if !cfg.Options.Quiet {
		fmt.Printf("wrote %d messages to %s\n", len(messages), strings.Join(outputs, ", "))
		fmt.Printf("scanned %d channel messages, %d API requests, %d rate limit responses\n",
			selected.scanned, client.requests, client.rateLimitHits)
	}
}
