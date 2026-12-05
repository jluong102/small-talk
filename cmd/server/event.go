package main

import (
	"context"
	"encoding/json"

	"github.com/jluong102/small-talk/internal/logger"
	"github.com/jluong102/small-talk/internal/messages"
)

// Use this to handle ws events
func processEvent(ctx context.Context, hub *Hub, data []byte) {
	decoded := new(messages.BaseMessage)

	err := json.Unmarshal(data, decoded)

	if err != nil {

	}

	logger.Log().Info("event received", "event", decoded)
}
