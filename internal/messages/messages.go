package messages

import (
	"encoding/json"

	"github.com/jluong102/small-talk/internal/error-types"
	"github.com/jluong102/small-talk/internal/validation"
)

// Possible message types, use SCREAM_CASE
const (
	INIT_CONN MessageT = "init"
	MESSAGE   MessageT = "message"
)

// Add all inner payload types here
type IPayload interface {
	Message | InitConnection
}

// Used for message type in payload struct
type MessageT string

// This is used to encapuslate all payloads
type BaseMessage struct {
	Type    MessageT `json:"type"`    // Use to define what the message is
	Payload any      `json:"payload"` // Should contain another struct of the actual data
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

// Valudate Message
func (this Message) ValidateMessage() (bool, error) {
	if !validation.ValidateUser(this.User) {
		return false, errortypes.MessageValidationError("failed to validate user: %s")
	}

	return true, nil
}

/*
 * This function is used to parse out
 * the inner payload from the any type into
 * the actual struct.
 */
func ParseInnerPayload[T IPayload](base *BaseMessage) (*T, error) {
	encoded, err := json.Marshal(base.Payload)

	if err != nil {
		return nil, err
	}

	parse := new(T)
	err = json.Unmarshal(encoded, parse)

	if err != nil {
		return nil, err
	}

	return parse, nil
}
