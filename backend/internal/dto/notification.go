package dto

type Notification struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	When   string `json:"when"`
	Unread bool   `json:"unread"`
}
