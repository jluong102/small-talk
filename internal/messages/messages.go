package messages

type Message struct {
	Message string `json:"message"`
	User    string `json:"user"`
}

type InitConnection struct {
	Connection bool   `json:"connection"` // Should always be true
	Room       string `json:"room"`       // Where we connected
}
