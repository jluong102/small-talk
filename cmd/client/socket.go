package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/coder/websocket"

	"github.com/jluong102/small-talk/internal/exitcodes"
)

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

	readDone := make(chan struct{})

	// TODO: move somewhere else
	go func() {
		defer close(readDone)

		for {
			msgType, data, err := conn.Read(ctx)

			if err != nil {
				if websocket.CloseStatus(err) == websocket.StatusNormalClosure {
					log.Printf("Server connection closed")

					return
				}

				if ctx.Err() != nil {
					log.Printf("OS Interrupt")

					return
				}

				// Something else happened
				log.Printf("Read error: %v", err)

				return
			}

			fmt.Printf("-> %v: %d", msgType, data)
		}
	}()

	select {
	case <-readDone:
	case <-ctx.Done():
	}
}
