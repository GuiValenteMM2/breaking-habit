package api

type Habit struct {
	Id          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Duration    uint   `json:"duration,omitempty"`
	Done        rune   `json:"done,omitempty"`
	CreatedAt   string `json:"createdAt"`
	Rating      string `json:"rating"`
}
