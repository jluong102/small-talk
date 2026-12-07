package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/coder/websocket"

	"github.com/jluong102/small-talk/internal/exitcodes"
	"github.com/jluong102/small-talk/internal/messages"
)

// Make sure we get out inital connection
func waitConnection(ctx context.Context, conn *websocket.Conn) error {
	_, data, err := read(ctx, conn)

	if err != nil {
		return err
	}

	var msg messages.BaseMessage

	if err := json.Unmarshal(data, &msg); err != nil {
		log.Printf("%v", msg) // DEBUG, remove later
		return err
	}

	// Make sure the message type is correct
	if msg.Type != messages.INIT_CONN {
		// TODO: Add error
	}

	inner, err := messages.ParseInnerPayload[messages.InitConnection](&msg)

	// Make sure connection is good
	if err != nil {
		return err
	} else if !inner.Connection {
		// TODO: Add error
	}

	log.Printf("connected to room %s", inner.Room)

	return nil
}

func read(ctx context.Context, conn *websocket.Conn) (websocket.MessageType, []byte, error) {
	msgType, data, err := conn.Read(ctx)

	// TODO: fix returns
	if err != nil {
		if websocket.CloseStatus(err) == websocket.StatusNormalClosure {
			log.Printf("server connection closed")

			return 0, nil, nil
		}

		if ctx.Err() != nil {
			log.Printf("OS Interrupt")

			os.Exit(exitcodes.NO_ERROR)
		}

		// Something else happened
		log.Printf("read error: %v", err)

		return 0, nil, nil
	}

	return msgType, data, err
}

// Send standard message
func sendMsg(ctx context.Context, conn *websocket.Conn, text string) error {
	encrypted, err := encrypt(text)

	if err != nil {
		return err
	}

	msg := messages.Message{
		Message: encrypted,
		User:    gUser,
	}

	payload := &messages.BaseMessage{
		Type:    messages.MESSAGE,
		Payload: msg,
	}

	jsonBytes, err := json.Marshal(payload)

	// Should not need to worry about this
	if err != nil {
		return err
	}

	return conn.Write(ctx, websocket.MessageText, jsonBytes)
}

func connect() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	dialCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	conn, _, err := websocket.Dial(dialCtx, fmt.Sprintf("ws://%s:%d/ws", gServer, gPort), &websocket.DialOptions{
		HTTPHeader: http.Header{
			"Origin": []string{fmt.Sprintf("http://localhost:%d", gPort)},
		}})

	cancel()

	// Unable to connect
	if err != nil {
		log.Printf("failed to connect: %v", err)
		os.Exit(exitcodes.HTTP_CLIENT_CONNECT_ERROR)
	}

	defer func() {
		_ = conn.Close(websocket.StatusNormalClosure, "client exiting")
	}()

	// TODO: Make meaningful
	readDone := make(chan struct{})
	writeDone := make(chan struct{})

	// Make sure we connected to server
	if err := waitConnection(ctx, conn); err != nil {
		log.Printf("failed to connected to server: %s", err)

		return // TOOD: Update exit code
	}

	go readSocket(ctx, conn, readDone)
	go writeSocket(ctx, conn, writeDone)

	select {
	case <-readDone:
	case <-ctx.Done():
	}
}

// Continue to read from socket
func readSocket(ctx context.Context, conn *websocket.Conn, readDone chan struct{}) {
	defer close(readDone)

	for {
		msgType, data, err := read(ctx, conn)

		if err != nil {
			log.Printf("failed to read from server: %s", err)
		} else { // TODO: Parse based on each message
			processEvent(ctx, conn, msgType, data)
		}
	}
}

// Continue to write back to socket
func writeSocket(ctx context.Context, conn *websocket.Conn, writeDone chan struct{}) {
	defer close(writeDone)

	for {
		reader := bufio.NewReader(os.Stdin)

		fmt.Print(">>>| ")
		input, err := reader.ReadString('\n')

		if err != nil {
			log.Println("failed to parse input")
			continue
		}

		if err := sendMsg(ctx, conn, input); err != nil {
			log.Printf("failed to send message: %s", err)
			continue
		}
	}
}
