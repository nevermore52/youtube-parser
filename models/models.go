package models

import "time"

type Channel struct {
	ID              int       `json:"id"`
	ChannelID       string    `json:"channel_id"`
	ChannelName     string    `json:"channel_name"`
	ChannelURL      string    `json:"channel_url"`
	Description     string    `json:"description"`
	SubscriberCount int64     `json:"subscriber_count"`
	VideoCount      int64     `json:"video_count"`
	Country         string    `json:"country"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type Contact struct {
	ID         int       `json:"id"`
	ChannelID  int       `json:"channel_id"`
	Email      string    `json:"email"`
	Website    string    `json:"website"`
	Twitter    string    `json:"twitter"`
	Instagram  string    `json:"instagram"`
	Facebook   string    `json:"facebook"`
	Telegram   string    `json:"telegram"`
	OtherLinks string    `json:"other_links"`
	CreatedAt  time.Time `json:"created_at"`
}

type ChannelWithContacts struct {
	Channel  Channel
	Contacts []Contact
}

type SearchQuery struct {
	ID            int       `json:"id"`
	Query         string    `json:"query"`
	ChannelsFound int       `json:"channels_found"`
	EmailsFound   int       `json:"emails_found"`
	CreatedAt     time.Time `json:"created_at"`
}
