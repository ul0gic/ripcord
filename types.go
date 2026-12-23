// Does:  Defines the selected conversation and the fields needed to read a Discord message.
// Holds: Only the message ID, account identity, original text and UTC time leave the selector.
package main

import "time"

type Export struct {
	ChannelID    string    `json:"channel_id"`
	ExportedAt   time.Time `json:"exported_at"`
	MessageCount int       `json:"message_count"`
	Messages     []Message `json:"messages"`
}

type Message struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Username  string    `json:"username"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
}

type apiMessage struct {
	ID        string    `json:"id"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
	Author    struct {
		ID          string `json:"id"`
		Username    string `json:"username"`
		GlobalName  string `json:"global_name"`
		DisplayName string `json:"display_name"`
		Bot         bool   `json:"bot"`
	} `json:"author"`
}
