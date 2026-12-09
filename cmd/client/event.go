package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/coder/websocket"

	"github.com/jluong102/small-talk/internal/messages"
)

func processEvent(ctx context.Context, conn *websocket.Conn, msgType websocket.MessageType, data []byte) {
	decoded := new(messages.BaseMessage)
	err := json.Unmarshal(data, decoded)

	if err != nil {
		log.Printf("failed to parse incoming event: %s", err)

		return
	} else if decoded.Type == "" {
		log.Printf("no event type found")

		return
	}

	// Cycle possible events
	switch decoded.Type {
	case messages.MESSAGE:
		messageEvent(ctx, decoded)
	default:
		log.Printf("unknown event type recieved: %s", decoded.Type)
		return
	}
}

func messageEvent(ctx context.Context, data *messages.BaseMessage) {
	inner, err := messages.ParseInnerPayload[messages.Message](data)

	if err != nil {
		log.Printf("failed to process message event: %s", err)
		log.Printf("%s", OUT_PROMPT)

		return
	}

	decrypted, err := decrypt(inner.Message)

	if err != nil {
		fmt.Printf("\n") // Make sure we log to newline
		log.Printf("failed to decrpt message: %s", err)
		fmt.Printf("%s", OUT_PROMPT)

		return
	}

	fmt.Printf("\n<<<[%s] %s", inner.User, decrypted)
	fmt.Printf("%s", OUT_PROMPT)

}
