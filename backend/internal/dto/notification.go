package dto

// Notification is one alert shown in the UI's notification list. These are
// computed per request (not stored), so there is no "From..." converter — the
// handler builds them directly. When is a human label like "2h ago".
type Notification struct {
	ID     string `json:"id"`
	Text   string `json:"text"`
	When   string `json:"when"`
	Unread bool   `json:"unread"`
}
