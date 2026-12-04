package messages

// This is used to encapuslate all payloads
type BaseMessage struct {
	Type    string `json:"type"`    // Use to define what the message is
	Payload any    `json:"payload"` // Should contain another struct of the actual data
}

// Basic message
type Message struct {
	Message string `json:"message"` // Contents
	User    string `json:"user"`    // Who sent it
}

// To establish connection
type InitConnection struct {
	Connection bool   `json:"connection"` // Should always be true
	Room       string `json:"room"`       // Where we connected
}
