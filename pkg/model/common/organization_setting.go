package common

import "time"

type OrganizationSetting struct {
	DateCount  int       `json:"date_count"`
	MediaCount int       `json:"media_count"`
	CountDown  CountDown `json:"count_down"`
	IsExpired  bool      `json:"is_expired"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
}

type CountDown struct {
	DateCount  int `json:"date_count"`
	MediaCount int `json:"media_count"`
}
